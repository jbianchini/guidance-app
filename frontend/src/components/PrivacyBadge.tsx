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
    <div className="privacy-badge" role="status" aria-label="Privacy status">
      <span className={`dot ${cameraActive && !isPaused ? 'dot-live' : 'dot-off'}`} />
      <span>
        Camera: <strong>{cameraActive ? (isPaused ? 'Paused' : 'Active') : 'Off'}</strong>
      </span>
      <span className="sep">|</span>
      <span>
        Privacy: <strong>RAM only ({framesInRam}/{capacity} frames, 0 on disk)</strong>
      </span>
      <span className="sep">|</span>
      <span>100% Localhost</span>
    </div>
  );
};
