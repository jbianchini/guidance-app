import type { SessionMode, TaskStep } from '../api/types.ts';

export type AssistantVisualState = 'idle' | 'watching' | 'thinking' | 'paused' | 'error';

export function deriveVisualState(
  mode: SessionMode,
  cameraActive: boolean,
  isThinking: boolean,
  hasError: boolean,
): AssistantVisualState {
  if (hasError) return 'error';
  if (isThinking) return 'thinking';
  if (mode === 'paused') return 'paused';
  if (cameraActive) return 'watching';
  return 'idle';
}

export function canSendFrames(mode: SessionMode): boolean {
  return mode !== 'paused';
}

export function formatModeLabel(mode: SessionMode): string {
  switch (mode) {
    case 'on_demand':
      return 'On demand (default)';
    case 'assisted':
      return 'Assisted (events)';
    case 'paused':
      return 'Observation paused';
  }
}

export function countConfirmedSteps(steps: TaskStep[]): { confirmed: number; total: number } {
  const confirmed = steps.filter((s) => s.status === 'confirmed' && s.confirmed_by_user).length;
  return { confirmed, total: steps.length };
}
