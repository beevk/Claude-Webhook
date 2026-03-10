import type { HookConfig } from '../types';

const EVENT_ICONS: Record<string, string> = {
  tool_use: '\u{1F527}',
  tool_result: '\u{2705}',
  tool_failure: '\u{274C}',
  thinking_start: '\u{1F4AD}',
  thinking_end: '\u{2728}',
  permission_request: '\u{1F512}',
  notification: '\u{1F514}',
  session_start: '\u{25B6}\u{FE0F}',
  session_end: '\u{23F9}\u{FE0F}',
  subagent_complete: '\u{1F916}',
  compact_start: '\u{1F4E6}',
};

const EVENT_COLORS: Record<string, string> = {
  tool_use: 'border-indigo-500/40 bg-blue-500/5',
  tool_result: 'border-indigo-500/40 bg-green-500/5',
  tool_failure: 'border-indigo-500/40 bg-red-500/5',
  thinking_start: 'border-indigo-500/40 bg-purple-500/5',
  thinking_end: 'border-indigo-500/40 bg-purple-500/5',
  permission_request: 'border-indigo-500/40 bg-amber-500/5',
  notification: 'border-indigo-500/40 bg-cyan-500/5',
  session_start: 'border-indigo-500/40 bg-emerald-500/5',
  session_end: 'border-indigo-500/40 bg-slate-500/5',
  subagent_complete: 'border-indigo-500/40 bg-indigo-500/5',
  compact_start: 'border-indigo-500/40 bg-orange-500/5',
};

interface HookCardProps {
  config: HookConfig;
  onToggle: (eventType: string, enabled: boolean) => void;
  onSoundChange: (eventType: string) => void;
}

export function HookCard({ config, onToggle, onSoundChange }: HookCardProps) {
  const icon = EVENT_ICONS[config.eventType] || '\u{1F50A}';
  const colorClass = EVENT_COLORS[config.eventType] || 'border-slate-500/40 bg-slate-500/5';

  return (
    <div
      className={`relative rounded-lg border p-4 transition-all duration-200 ${
        config.enabled
          ? colorClass
          : 'border-slate-700/50 bg-slate-800/30 opacity-50'
      }`}
    >
      <div className="flex items-start justify-between mb-3">
        <div className="flex items-center gap-2">
          <span className="text-lg">{icon}</span>
          <h3 className="font-medium text-sm text-white">{config.displayName}</h3>
        </div>
        <button
          onClick={() => onToggle(config.eventType, !config.enabled)}
          className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors ${
            config.enabled ? 'bg-indigo-500' : 'bg-slate-600'
          }`}
        >
          <span
            className={`inline-block h-4 w-4 rounded-full bg-white transition-transform ${
              config.enabled ? 'translate-x-6' : 'translate-x-1'
            }`}
          />
        </button>
      </div>
      <div className="flex items-center gap-2">
        <button
          onClick={() => onSoundChange(config.eventType)}
          className="text-xs text-slate-400 hover:text-slate-200 bg-slate-700/50 px-2 py-1 rounded transition-colors"
        >
          {config.soundFile || 'Default sound'}
        </button>
      </div>
    </div>
  );
}
