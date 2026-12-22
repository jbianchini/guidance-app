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
  const [statusNote, setStatusNote] = useState<string>('No frame captured in this session yet.');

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
      return canvas.toDataURL('image/jpeg', 0.85);
    }
    return previewDataUrl;
  };

  useEffect(() => {
    if (onRegisterGrabber) {
      onRegisterGrabber(() => grabCurrentJPEG(1280));
    }
  });

  // Milestone 2: Periodic 1 FPS lightweight perception sampling in 'assisted' mode with backpressure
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
        'The browser does not provide getUserMedia in this context. Upload a test JPEG below.',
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
        `Could not access the webcam (${msg}). Use Upload JPEG / Fixture to continue without a camera.`,
      );
      setCameraActive(false);
      onCameraStateChange(false);
    }
  };

  const handleManualCapture = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(1280);
    if (!jpeg) {
      setCameraError('Start the camera or upload a JPEG first.');
      return;
    }
    await onCaptureFrame(jpeg);
    setStatusNote(`JPEG frame processed by lightweight perception (${new Date().toLocaleTimeString()}).`);
  };

  const handleStaticBurstTest = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(640);
    if (!jpeg) {
      setCameraError('Start the camera or upload a JPEG before testing deduplication.');
      return;
    }
    for (let i = 0; i < 3; i++) {
      await onCaptureFrame(jpeg);
    }
    setStatusNote('Static burst (3 identical frames) sent: deduplication checked without calling the VLM.');
  };

  const handleAnalyzeClick = async () => {
    if (isPaused) return;
    const jpeg = grabCurrentJPEG(1280) || undefined;
    await onAnalyzeNow(jpeg);
    if (jpeg) {
      setStatusNote(`VLM visual analysis requested (${new Date().toLocaleTimeString()}).`);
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
            `Image «${file.name}» previewed (session paused: not sent to the backend).`,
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
        <h2>Visual view (webcam / image fixture)</h2>
        <span className="status-caption">{statusNote}</span>
      </div>

      {cameraError && <div className="alert alert-warning">{cameraError}</div>}

      {isPaused && (
        <div className="alert alert-info">
          ⏸ <strong>Observation paused:</strong> No new frames are uploaded until you
          switch to On demand or Assisted mode.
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
            alt="Uploaded frame or fixture"
            className="preview-image"
          />
        )}
        {!cameraActive && !previewDataUrl && (
          <div className="viewport-placeholder">
            <p>📷 Camera stopped</p>
            <p className="muted">
              Start the webcam or upload a test JPEG (e.g.{' '}
              <code>tests/fixtures/sample_board.jpg</code>).
            </p>
          </div>
        )}
      </div>

      <div className="controls-row">
        {!cameraActive ? (
          <button type="button" className="btn btn-secondary" onClick={startCamera}>
            🎥 Start Webcam
          </button>
        ) : (
          <button type="button" className="btn btn-danger" onClick={stopCamera}>
            ⏹ Stop Webcam
          </button>
        )}

        <button
          type="button"
          className="btn btn-secondary"
          disabled={disabled || isPaused || (!cameraActive && !previewDataUrl)}
          onClick={handleManualCapture}
        >
          📸 Capture frame to RAM
        </button>

        <button
          type="button"
          className="btn btn-secondary"
          disabled={disabled || isPaused || (!cameraActive && !previewDataUrl)}
          onClick={handleStaticBurstTest}
          title="Send 3 identical frames to verify they are filtered without triggering the VLM"
        >
          🔄 Test static scene (x3)
        </button>

        <button
          type="button"
          className="btn btn-primary"
          disabled={disabled || isPaused}
          onClick={handleAnalyzeClick}
        >
          🔍 Analyze now (VLM)
        </button>

        <label className="btn btn-outline file-label">
          📁 Upload JPEG / Fixture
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
