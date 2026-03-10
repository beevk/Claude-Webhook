import { useState, useEffect, useCallback } from 'react';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { GetRecentEvents } from '../../wailsjs/go/main/App';
import type { HookEvent } from '../types';

const MAX_EVENTS = 100;

let eventIdCounter = 0;

export function useEventFeed() {
  const [events, setEvents] = useState<(HookEvent & { _id: number })[]>([]);

  useEffect(() => {
    // Load existing events on mount
    GetRecentEvents().then(existing => {
      if (existing && existing.length > 0) {
        const withIds = [...existing].reverse().map(e => ({ ...e, _id: eventIdCounter++ }));
        setEvents(withIds);
      }
    }).catch(console.error);

    // Subscribe to new events
    const cancel = EventsOn('hook-event', (event: HookEvent) => {
      setEvents(prev => {
        const next = [{ ...event, _id: eventIdCounter++ }, ...prev];
        return next.length > MAX_EVENTS ? next.slice(0, MAX_EVENTS) : next;
      });
    });

    return cancel;
  }, []);

  const clearEvents = useCallback(() => setEvents([]), []);

  return { events, clearEvents };
}
