import { useState, useEffect } from 'react';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { GetRecentEvents } from '../../wailsjs/go/main/App';
import type { HookEvent } from '../types';

const MAX_EVENTS = 100;

export function useEventFeed() {
  const [events, setEvents] = useState<HookEvent[]>([]);

  useEffect(() => {
    // Load existing events on mount
    GetRecentEvents().then(existing => {
      if (existing && existing.length > 0) {
        setEvents(existing.reverse());
      }
    }).catch(console.error);

    // Subscribe to new events
    const cancel = EventsOn('hook-event', (event: HookEvent) => {
      setEvents(prev => {
        const next = [event, ...prev];
        return next.length > MAX_EVENTS ? next.slice(0, MAX_EVENTS) : next;
      });
    });

    return cancel;
  }, []);

  const clearEvents = () => setEvents([]);

  return { events, clearEvents };
}
