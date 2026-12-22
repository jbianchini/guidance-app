import test from 'node:test';
import assert from 'node:assert/strict';
import { GuideLocalApiClient } from './client.ts';

test('GuideLocalApiClient sends session creation and ask requests to local backend', async () => {
  const calls: Array<{ url: string; method: string; body: string }> = [];

  const mockFetch = async (input: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const url = String(input);
    const method = init?.method || 'GET';
    const body = typeof init?.body === 'string' ? init.body : '';
    calls.push({ url, method, body });

    if (url.endsWith('/api/sessions') && method === 'POST') {
      return new Response(
        JSON.stringify({
          session: { id: 'sess-1', goal: 'Install RAM', mode: 'on_demand', status: 'active' },
          steps: [],
          messages: [],
          observations: [],
          telemetry: { vlm_calls_total: 0, frame_buffer: { capacity: 10, current_frames: 0, persisted_to_disk: false } },
        }),
        { status: 201, headers: { 'Content-Type': 'application/json' } },
      );
    }

    if (url.endsWith('/api/sessions/sess-1/ask') && method === 'POST') {
      return new Response(
        JSON.stringify({
          assistant_message: {
            id: 'msg-2',
            session_id: 'sess-1',
            role: 'assistant',
            content: 'Se observan 4 ranuras DDR4.',
            created_at: new Date().toISOString(),
          },
          visual_uncertain: false,
          telemetry: { vlm_calls_total: 1, frame_buffer: { capacity: 10, current_frames: 1, persisted_to_disk: false } },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      );
    }

    return new Response(JSON.stringify({ error: 'Unknown route' }), { status: 404 });
  };

  const client = new GuideLocalApiClient('http://127.0.0.1:8080', mockFetch as typeof fetch);
  const created = await client.createSession('Install RAM', 'on_demand');
  assert.equal(created.session.id, 'sess-1');

  const askRes = await client.ask('sess-1', { question: 'What do you see?', analyzeNow: true });
  assert.equal(askRes.assistant_message.content, 'Se observan 4 ranuras DDR4.');
  assert.equal(calls.length, 2);
});
