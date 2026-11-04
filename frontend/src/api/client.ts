import type {
  AskResponse,
  FrameBufferStats,
  HealthReport,
  Observation,
  Session,
  SessionDetail,
  SessionMode,
  SessionStatus,
  StepStatus,
  TaskStep,
} from './types.ts';

export class GuideLocalApiClient {
  private readonly baseUrl: string;
  private readonly fetchImpl: typeof fetch;

  constructor(baseUrl = '', fetchImpl: typeof fetch = globalThis.fetch.bind(globalThis)) {
    this.baseUrl = baseUrl.replace(/\/$/, '');
    this.fetchImpl = fetchImpl;
  }

  private async request<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await this.fetchImpl(`${this.baseUrl}${path}`, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        ...(init?.headers || {}),
      },
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      const msg = (data && typeof data.error === 'string') ? data.error : `Error HTTP ${res.status}`;
      throw new Error(msg);
    }
    return data as T;
  }

  async getHealth(): Promise<HealthReport> {
    return this.request<HealthReport>('/api/health');
  }

  async listSessions(): Promise<{ sessions: Session[] }> {
    return this.request<{ sessions: Session[] }>('/api/sessions');
  }

  async createSession(goal: string, mode: SessionMode = 'on_demand', steps?: string[]): Promise<SessionDetail> {
    return this.request<SessionDetail>('/api/sessions', {
      method: 'POST',
      body: JSON.stringify({ goal, mode, steps }),
    });
  }

  async getSession(id: string): Promise<SessionDetail> {
    return this.request<SessionDetail>(`/api/sessions/${encodeURIComponent(id)}`);
  }

  async updateSession(
    id: string,
    patch: { goal?: string; mode?: SessionMode; status?: SessionStatus },
  ): Promise<SessionDetail> {
    return this.request<SessionDetail>(`/api/sessions/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(patch),
    });
  }

  async uploadFrame(
    sessionId: string,
    imageBase64: string,
    captureTimestamp = new Date().toISOString(),
  ): Promise<{ frame_id: string; buffer_stats: FrameBufferStats }> {
    return this.request<{ frame_id: string; buffer_stats: FrameBufferStats }>(
      `/api/sessions/${encodeURIComponent(sessionId)}/frames`,
      {
        method: 'POST',
        body: JSON.stringify({
          image_base64: imageBase64,
          capture_timestamp: captureTimestamp,
        }),
      },
    );
  }

  async ask(
    sessionId: string,
    params: { question?: string; analyzeNow?: boolean; imageBase64?: string },
  ): Promise<AskResponse> {
    return this.request<AskResponse>(`/api/sessions/${encodeURIComponent(sessionId)}/ask`, {
      method: 'POST',
      body: JSON.stringify({
        question: params.question || '',
        analyze_now: Boolean(params.analyzeNow),
        image_base64: params.imageBase64 || '',
        capture_timestamp: new Date().toISOString(),
      }),
    });
  }

  async addStep(sessionId: string, title: string): Promise<TaskStep> {
    return this.request<TaskStep>(`/api/sessions/${encodeURIComponent(sessionId)}/steps`, {
      method: 'POST',
      body: JSON.stringify({ title }),
    });
  }

  async confirmStep(sessionId: string, stepId: string, status: StepStatus = 'confirmed'): Promise<TaskStep> {
    return this.request<TaskStep>(
      `/api/sessions/${encodeURIComponent(sessionId)}/steps/${encodeURIComponent(stepId)}/confirm`,
      {
        method: 'POST',
        body: JSON.stringify({ status }),
      },
    );
  }

  async getEvents(sessionId: string, limit = 50, offset = 0): Promise<{ events: Observation[] }> {
    return this.request<{ events: Observation[] }>(
      `/api/sessions/${encodeURIComponent(sessionId)}/events?limit=${limit}&offset=${offset}`,
    );
  }
}
