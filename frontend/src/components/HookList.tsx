import { HookCard } from './HookCard';
import type { HookConfig } from '../types';

interface HookListProps {
  configs: HookConfig[];
  loading: boolean;
  onToggle: (eventType: string, enabled: boolean) => void;
  onSoundChange: (eventType: string) => void;
}

export function HookList({ configs, loading, onToggle, onSoundChange }: HookListProps) {
  if (loading) {
    return (
      <div className="flex items-center justify-center py-12 text-slate-400">
        Loading hook configurations...
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 p-6">
      {configs.map(config => (
        <HookCard
          key={config.eventType}
          config={config}
          onToggle={onToggle}
          onSoundChange={onSoundChange}
        />
      ))}
    </div>
  );
}
