import test from 'node:test';
import assert from 'node:assert/strict';
import {
  canSendFrames,
  countConfirmedSteps,
  deriveVisualState,
  formatModeLabel,
} from './sessionLogic.ts';
import type { TaskStep } from '../api/types.ts';

test('deriveVisualState reflects paused, thinking, watching, and error states accurately', () => {
  assert.equal(deriveVisualState('on_demand', false, false, false), 'idle');
  assert.equal(deriveVisualState('on_demand', true, false, false), 'watching');
  assert.equal(deriveVisualState('on_demand', true, true, false), 'thinking');
  assert.equal(deriveVisualState('paused', true, false, false), 'paused');
  assert.equal(deriveVisualState('on_demand', true, false, true), 'error');
});

test('canSendFrames blocks frame transmission when session is paused', () => {
  assert.equal(canSendFrames('on_demand'), true);
  assert.equal(canSendFrames('assisted'), true);
  assert.equal(canSendFrames('paused'), false);
  assert.equal(formatModeLabel('paused'), 'Observación pausada');
});

test('countConfirmedSteps only counts human-confirmed steps', () => {
  const steps: TaskStep[] = [
    {
      id: '1',
      session_id: 's1',
      step_order: 1,
      title: 'Paso 1',
      status: 'confirmed',
      source: 'user',
      confirmed_by_user: true,
      created_at: '',
    },
    {
      id: '2',
      session_id: 's1',
      step_order: 2,
      title: 'Paso 2 sugerido por IA',
      status: 'pending',
      source: 'assistant',
      confirmed_by_user: false,
      created_at: '',
    },
  ];
  assert.deepEqual(countConfirmedSteps(steps), { confirmed: 1, total: 2 });
});
