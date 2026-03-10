import { useState, useEffect, useCallback } from 'react';
import { GetWebhookPort, SetWebhookPort, RestartServer, GetServerStatus } from '../../wailsjs/go/main/App';

export function useWebhookPort() {
  const [configuredPort, setConfiguredPort] = useState(3067);
  const [runningPort, setRunningPort] = useState(3067);
  const [restarting, setRestarting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadPorts = useCallback(async () => {
    try {
      const [cfgPort, status] = await Promise.all([
        GetWebhookPort(),
        GetServerStatus(),
      ]);
      setConfiguredPort(cfgPort);
      setRunningPort(status.port as number);
    } catch (err) {
      console.error('Failed to load port info:', err);
    }
  }, []);

  useEffect(() => { loadPorts(); }, [loadPorts]);

  const updatePort = useCallback(async (port: number) => {
    setError(null);
    try {
      await SetWebhookPort(port);
      setConfiguredPort(port);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setError(msg);
    }
  }, []);

  const restartServer = useCallback(async () => {
    setError(null);
    setRestarting(true);
    try {
      await RestartServer();
      const status = await GetServerStatus();
      setRunningPort(status.port as number);
      setConfiguredPort(status.port as number);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setError(msg);
    } finally {
      setRestarting(false);
    }
  }, []);

  const isDirty = configuredPort !== runningPort;

  return { configuredPort, runningPort, isDirty, restarting, error, updatePort, restartServer };
}
