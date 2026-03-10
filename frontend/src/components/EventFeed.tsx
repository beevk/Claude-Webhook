import { useEffect, useRef } from 'react';
import type { HookEvent } from '../types';
import { ShortcutHint } from './ShortcutHint';

const BADGE_COLORS: Record<string, string> = {
  tool_use: 'bg-blue-500/20 text-blue-300',
  tool_result: 'bg-green-500/20 text-green-300',
  tool_failure: 'bg-red-500/20 text-red-300',
  thinking_start: 'bg-purple-500/20 text-purple-300',
  thinking_end: 'bg-purple-500/20 text-purple-300',
  permission_request: 'bg-amber-500/20 text-amber-300',
  notification: 'bg-cyan-500/20 text-cyan-300',
  session_start: 'bg-emerald-500/20 text-emerald-300',
  session_end: 'bg-slate-500/20 text-slate-300',
  subagent_complete: 'bg-indigo-500/20 text-indigo-300',
  compact_start: 'bg-orange-500/20 text-orange-300',
};

const MIN_HEIGHT = 100;
const COLLAPSE_THRESHOLD = 60;

interface EventFeedProps {
  events: (HookEvent & { _id: number })[];
  expanded: boolean;
  onToggle: () => void;
  onClear: () => void;
  panelHeight: number;
  onHeightChange: (height: number) => void;
}

function formatTime(timestamp: number): string {
  const date = new Date(timestamp * 1000);
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

export function EventFeed({ events, expanded, onToggle, onClear, panelHeight, onHeightChange }: EventFeedProps) {
  const dragRef = useRef<{ startY: number; startHeight: number } | null>(null);
  const propsRef = useRef({ expanded, onToggle, onHeightChange, panelHeight });
  propsRef.current = { expanded, onToggle, onHeightChange, panelHeight };

  useEffect(() => {
    const handleMouseMove = (e: MouseEvent) => {
      if (!dragRef.current) return;
      const delta = dragRef.current.startY - e.clientY;
      const newHeight = dragRef.current.startHeight + delta;
      const maxHeight = Math.floor(window.innerHeight * 0.7);

      if (newHeight < COLLAPSE_THRESHOLD) {
        dragRef.current = null;
        if (propsRef.current.expanded) propsRef.current.onToggle();
        return;
      }

      propsRef.current.onHeightChange(Math.min(Math.max(newHeight, MIN_HEIGHT), maxHeight));
    };

    const handleMouseUp = () => {
      dragRef.current = null;
    };

    window.addEventListener('mousemove', handleMouseMove);
    window.addEventListener('mouseup', handleMouseUp);
    return () => {
      window.removeEventListener('mousemove', handleMouseMove);
      window.removeEventListener('mouseup', handleMouseUp);
    };
  }, []);

  const handleMouseDown = (e: React.MouseEvent) => {
    e.preventDefault();
    if (!expanded) {
      onToggle();
      return;
    }
    dragRef.current = { startY: e.clientY, startHeight: panelHeight };
  };

  return (
    <div className="border-t border-slate-700">
      {/* Resize handle */}
      <div
        onMouseDown={handleMouseDown}
        className="h-1.5 cursor-row-resize group flex items-center justify-center hover:bg-slate-700/50 transition-colors"
      >
        <div className="w-10 h-0.5 rounded-full bg-slate-600 group-hover:bg-slate-400 transition-colors" />
      </div>

      <div className="flex items-center justify-between px-6 py-2">
        <button
          onClick={onToggle}
          className="flex items-center gap-2 text-sm text-slate-400 hover:text-white transition-colors"
        >
          <span className="flex items-center gap-2">
            Event Feed
            <ShortcutHint shortcutKey="E" />
            {events.length > 0 && (
              <span className="bg-indigo-500/20 text-indigo-300 px-2 py-0.5 rounded-full text-xs">
                {events.length}
              </span>
            )}
          </span>
          <span>{expanded ? '\u25BC' : '\u25B2'}</span>
        </button>
        <div className="flex items-center gap-2">
          {events.length > 0 && (
            <span className="flex items-center gap-1.5">
              <ShortcutHint shortcutKey="C" />
              <button
                onClick={onClear}
                className="text-xs text-slate-500 hover:text-slate-300 transition-colors"
              >
                Clear
              </button>
            </span>
          )}
          {expanded && (
            <button
              onClick={onToggle}
              className="text-xs text-slate-500 hover:text-slate-300 transition-colors"
              title="Minimize"
            >
              ▾
            </button>
          )}
        </div>
      </div>

      {expanded && (
        <div className="px-6 pb-4">
          <div
            className="overflow-y-auto space-y-1"
            style={{ height: `${panelHeight}px` }}
          >
            {events.length === 0 ? (
              <p className="text-slate-500 text-sm text-center py-4">No events received yet</p>
            ) : (
              events.map((event, i) => {
                const badgeColor = BADGE_COLORS[event.eventType] || 'bg-slate-500/20 text-slate-300';
                return (
                  <div key={event._id} className="flex items-center gap-3 py-1.5 text-sm">
                    <span className="text-slate-500 text-xs font-mono w-20 shrink-0">
                      {formatTime(event.timestamp)}
                    </span>
                    <span className={`px-2 py-0.5 rounded text-xs font-medium ${badgeColor}`}>
                      {event.eventType}
                    </span>
                    <span className="text-slate-400 text-xs truncate">
                      {event.agentId}
                    </span>
                  </div>
                );
              })
            )}
          </div>
        </div>
      )}
    </div>
  );
}
