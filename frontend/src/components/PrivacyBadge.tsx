import React from 'react';
import type { SessionMode } from '../api/types.ts';

interface PrivacyBadgeProps {
  cameraActive: boolean;
  mode: SessionMode;
  framesInRam: number;
  capacity: number;
}

export const PrivacyBadge: React.FC<PrivacyBadgeProps> = ({
  cameraActive,
  mode,
  framesInRam,
  capacity,
}) => {
  const isPaused = mode === 'paused';
  return (
    <div className="privacy-badge" role="status" aria-label="Estado de privacidad">
      <span className={`dot ${cameraActive && !isPaused ? 'dot-live' : 'dot-off'}`} />
      <span>
        Cámara: <strong>{cameraActive ? (isPaused ? 'Pausada' : 'Activa') : 'Apagada'}</strong>
      </span>
      <span className="sep">|</span>
      <span>
        Privacidad: <strong>Solo RAM ({framesInRam}/{capacity} cuadros, 0 en disco)</strong>
      </span>
      <span className="sep">|</span>
      <span>100% Localhost</span>
    </div>
  );
};
