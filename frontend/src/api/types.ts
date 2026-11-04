export type SessionMode = 'on_demand' | 'assisted' | 'paused';
export type SessionStatus = 'active' | 'paused' | 'completed';
export type StepStatus = 'pending' | 'in_progress' | 'confirmed';
export type StepSource = 'user' | 'assistant' | 'manual';

export interface Session {
  id: string;
  goal: string;
  mode: SessionMode;
  status: SessionStatus;
  started_at: string;
  ended_at?: string;
  updated_at: string;
}

export interface TaskStep {
  id: string;
  session_id: string;
  step_order: number;
  title: string;
  status: StepStatus;
  source: StepSource;
  confirmed_by_user: boolean;
  confirmed_at?: string;
  created_at: string;
}

export interface ConversationMessage {
  id: string;
  session_id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  created_at: string;
  model_run_id?: string;
  frame_id?: string;
}

export interface Observation {
  event_id: string;
  session_id: string;
  timestamp: string;
  kind: string;
  source: string;
  confidence: number;
  summary: string;
  evidence_frame_id?: string;
  metadata?: Record<string, unknown>;
}

export interface FrameBufferStats {
  capacity: number;
  current_frames: number;
  frames_received: number;
  frames_discarded: number;
  static_frames_skipped: number;
  scene_changes_detected: number;
  latest_frame_id?: string;
  latest_captured_at?: string;
  latest_size_bytes: number;
  persisted_to_disk: boolean;
}

export interface SessionTelemetry {
  vlm_calls_total: number;
  vlm_calls_success: number;
  vlm_calls_error: number;
  vlm_avg_latency_ms: number;
  vlm_p95_latency_ms: number;
  last_model_used?: string;
  active_vlm_inference: boolean;
  frame_buffer: FrameBufferStats;
}

export interface SessionDetail {
  session: Session;
  steps: TaskStep[];
  messages: ConversationMessage[];
  observations: Observation[];
  candidate_catalog: string[];
  telemetry: SessionTelemetry;
}

export interface HealthReport {
  status: string;
  os: string;
  arch: string;
  num_cpu: number;
  gpu: {
    detected: boolean;
    vendor: string;
    name: string;
    vram_total?: string;
    vram_free?: string;
    driver_version?: string;
    notes?: string;
  };
  sqlite_ok: boolean;
  ollama: {
    reachable: boolean;
    base_url: string;
    configured_model: string;
    model_installed: boolean;
    mock_mode: boolean;
    installed_models: string[];
    vision_models_found: string[];
    install_command_hint?: string;
    error?: string;
  };
  perception: {
    reachable: boolean;
    base_url: string;
    enabled: boolean;
    status?: string;
    milestone?: string;
    error?: string;
  };
  privacy: {
    persists_frames_to_disk: boolean;
    frame_ring_buffer_size: number;
    local_only: boolean;
  };
}

export interface AskResponse {
  user_message?: ConversationMessage;
  assistant_message: ConversationMessage;
  suggested_step?: TaskStep;
  frame_id?: string;
  visual_uncertain: boolean;
  telemetry: SessionTelemetry;
}
