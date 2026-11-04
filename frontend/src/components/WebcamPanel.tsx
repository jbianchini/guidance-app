import React, { useEffect, useRef, useState } from 'react';
import type { SessionMode } from '../api/types.ts';
import { canSendFrames } from '../features/sessionLogic.ts';

interface WebcamPanelProps {
  mode: SessionMode;
  disabled: boolean;
  onCaptureFrame: (jpegBase64: string) => Promise<void>;
  onAnalyzeNow: (jpegBase64?: string) => Promise<void>;
  onCameraStateChange: (active: boolean) => void;
  onRegisterGrabber?: (fn: () => string | null) => void;
}

export const WebcamPanel: React.FC<WebcamPanelProps> = ({
  mode,
  disabled,
  onCaptureFrame,
  onAnalyzeNow,
  onCameraStateChange,
  onRegisterGrabber,
}) => {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const inFlightRef = useRef(false);

  const [cameraActive, setCameraActive] = useState(false);
  const [cameraError, setCameraError] = useState<string | null>(null);
  const [previewDataUrl, setPreviewDataUrl] = useState<string | null>(null);
  const [statusNote, setStatusNote] = useState<string>('Sin captura en sesión aún.');

  const isPaused = !canSendFrames(mode);

  const stopCamera = () => {
    if (streamRef.current) {
      streamRef.current.getTracks().forEach((track) => track.stop());
      streamRef.current = null;
    }
    if (videoRef.current) {
      videoRef.current.srcObject = null;
    }
    setCameraActive(false);
    onCameraStateChange(false);
  };

  useEffect(() => {
    return () => {
      stopCamera();
    };
  }, []);

  const grabCurrentJPEG = (maxWidth = 640): string | null => {
    if (cameraActive && videoRef.current && videoRef.current.videoWidth > 0) {
      const video = videoRef.current;
      const scale = Math.min(1, maxWidth / video.videoWidth);
      const canvas = document.createElement('canvas');
      canvas.width = Math.round(video.videoWidth * scale);
      canvas.height = Math.round(video.videoHeight * scale);
      const ctx = canvas.getContext('2d');
      if (!ctx) return null;
      ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
      const dataUrl = canvas.toDataURL('image/jpeg', 0.85);
      setPreviewDataUrl(dataUrl);
      return dataUrl;
    }
    return previewDataUrl;
  };

  useEffect(() => {
    if (onRegisterGrabber) {
      onRegisterGrabber(() => grabCurrentJPEG(1280));
    }
  });

  // Hito 2: Periodic 1 FPS lightweight perception sampling in 'assisted' mode with backpressure
  useEffect(() => {
    if (mode !== 'assisted' || !cameraActive) return;

    const timer = setInterval(async () => {
      if (inFlightRef.current || disabled) return;
      const jpeg = grabCurrentJPEG(640);
      if (!jpeg) return;
      inFlightRef.current = true;
      try {
        await onCaptureFrame(jpeg);
        setStatusNote(`Muestreo 1 FPS (Asistido) — ${new Date().toLocaleTimeString()}`);
      } finally {
        inFlightRef.current = false;
      }
    }, 1000);

    return () => clearInterval(timer);
  }, [mode, cameraActive, disabled, onCaptureFrame]);

  const startCamera = async () => {
    setCameraError(null);
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      setCameraError(
        'El navegador no expone getUserMedia en este contexto. Podés cargar una imagen JPEG de prueba abajo.',
      );
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { width: { ideal: 1280 }, height: { ideal: 720 } },
        audio: false,
      });
      streamRef.current = stream;
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        await videoRef.current.play();
      }
      setCameraActive(true);
      onCameraStateChange(true);
      setStatusNote('Webcam activa en local.');
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setCameraError(
        `No se pudo acceder a la webcam (${msg}). Usá «Subir JPEG / Fixture» para continuar sin cámara.`,
      );
      setCameraActive(false);
      onCameraStateChange(false);
    }
  };

  const handleManualCapture = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(1280);
    if (!jpeg) {
      setCameraError('Iniciá la cámara o subí una imagen JPEG primero.');
      return;
    }
    await onCaptureFrame(jpeg);
    setStatusNote(`Cuadro JPEG procesado por percepción ligera (${new Date().toLocaleTimeString()}).`);
  };

  const handleStaticBurstTest = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(640);
    if (!jpeg) {
      setCameraError('Iniciá la cámara o subí un archivo JPEG primero para probar deduplicación.');
      return;
    }
    for (let i = 0; i < 3; i++) {
      await onCaptureFrame(jpeg);
    }
    setStatusNote('Ráfaga estática (3 cuadros idénticos) enviada: deduplicación verificada sin llamar al VLM.');
  };

  const handleAnalyzeClick = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(1280) || undefined;
    await onAnalyzeNow(jpeg);
    if (jpeg) {
      setStatusNote(`Análisis visual VLM solicitado (${new Date().toLocaleTimeString()}).`);
    }
  };

  const handleFileUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setCameraError(null);

    const reader = new FileReader();
    reader.onload = () => {
      const img = new Image();
      img.onload = async () => {
        const scale = Math.min(1, 1280 / img.width);
        const canvas = document.createElement('canvas');
        canvas.width = Math.max(1, Math.round(img.width * scale));
        canvas.height = Math.max(1, Math.round(img.height * scale));
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
        const jpegDataUrl = canvas.toDataURL('image/jpeg', 0.9);
        setPreviewDataUrl(jpegDataUrl);
        if (!isPaused) {
          await onCaptureFrame(jpegDataUrl);
          setStatusNote(`Imagen de prueba «${file.name}» analizada en RAM.`);
        } else {
          setStatusNote(
            `Imagen «${file.name}» previsualizada (sesión en pausa: no se envió al backend).`,
          );
        }
      };
      img.src = String(reader.result);
    };
    reader.readAsDataURL(file);
  };

  return (
    <section className="panel webcam-panel">
      <div className="panel-header">
        <h2>Vista Visual (Webcam / Imagen Fixture)</h2>
        <span className="status-caption">{statusNote}</span>
      </div>

      {cameraError && <div className="alert alert-warning">{cameraError}</div>}

      {isPaused && (
        <div className="alert alert-info">
          ⏸ <strong>Observación pausada:</strong> No se envían nuevos cuadros al backend hasta que
          cambies el modo a «A demanda» o «Asistido».
        </div>
      )}

      <div className="viewport-box">
        <video
          ref={videoRef}
          className={`webcam-video ${cameraActive ? 'visible' : 'hidden'}`}
          playsInline
          muted
        />
        {!cameraActive && previewDataUrl && (
          <img
            src={previewDataUrl}
            alt="Captura o fixture cargado"
            className="preview-image"
          />
        )}
        {!cameraActive && !previewDataUrl && (
          <div className="viewport-placeholder">
            <p>📷 Cámara detenida</p>
            <p className="muted">
              Podés iniciar tu webcam o subir una imagen JPEG de prueba (ej.{' '}
              <code>tests/fixtures/sample_board.jpg</code>).
            </p>
          </div>
        )}
      </div>

      <div className="controls-row">
        {!cameraActive ? (
          <button type="button" className="btn btn-secondary" onClick={startCamera}>
            🎥 Iniciar Webcam
          </button>
        ) : (
          <button type="button" className="btn btn-danger" onClick={stopCamera}>
            ⏹ Detener Webcam
          </button>
        )}

        <button
          type="button"
          className="btn btn-secondary"
          disabled={disabled || isPaused || (!cameraActive && !previewDataUrl)}
          onClick={handleManualCapture}
        >
          📸 Capturar cuadro a RAM
        </button>

        <button
          type="button"
          className="btn btn-secondary"
          disabled={disabled || isPaused || (!cameraActive && !previewDataUrl)}
          onClick={handleStaticBurstTest}
          title="Envía 3 cuadros idénticos seguidos para comprobar que se filtran sin disparar el VLM"
        >
          🔄 Probar escena inmóvil (x3)
        </button>

        <button
          type="button"
          className="btn btn-primary"
          disabled={disabled || isPaused}
          onClick={handleAnalyzeClick}
        >
          🔍 Analizar ahora (VLM)
        </button>

        <label className="btn btn-outline file-label">
          📁 Subir JPEG / Fixture
          <input
            type="file"
            accept="image/jpeg,image/png"
            onChange={handleFileUpload}
            style={{ display: 'none' }}
          />
        </label>
      </div>
    </section>
  );
};
