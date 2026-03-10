export interface HookConfig {
  eventType: string;
  displayName: string;
  enabled: boolean;
  soundFile: string;
}

export interface HookEvent {
  agentId: string;
  eventType: string;
  timestamp: number;
  data: Record<string, unknown>;
}

export interface SoundInfo {
  name: string;
  bundled: boolean;
}
