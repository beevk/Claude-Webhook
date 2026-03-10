import { useState, useEffect, useCallback } from 'react';
import { GetAllHookConfigs, SetHookEnabled, SetHookSound } from '../../wailsjs/go/main/App';
import type { HookConfig } from '../types';

export function useHookConfigs() {
  const [configs, setConfigs] = useState<HookConfig[]>([]);
  const [loading, setLoading] = useState(true);

  const fetchConfigs = useCallback(async () => {
    try {
      const result = await GetAllHookConfigs();
      setConfigs(result || []);
    } catch (err) {
      console.error('Failed to fetch hook configs:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchConfigs();
  }, [fetchConfigs]);

  const toggleHook = useCallback(async (eventType: string, enabled: boolean) => {
    try {
      await SetHookEnabled(eventType, enabled);
      setConfigs(prev =>
        prev.map(c =>
          c.eventType === eventType ? { ...c, enabled } : c
        )
      );
    } catch (err) {
      console.error('Failed to toggle hook:', err);
    }
  }, []);

  const changeSound = useCallback(async (eventType: string, soundFile: string) => {
    try {
      await SetHookSound(eventType, soundFile);
      setConfigs(prev =>
        prev.map(c =>
          c.eventType === eventType ? { ...c, soundFile } : c
        )
      );
    } catch (err) {
      console.error('Failed to change sound:', err);
    }
  }, []);

  return { configs, loading, toggleHook, changeSound, refetch: fetchConfigs };
}
