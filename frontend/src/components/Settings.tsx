import { useState, useEffect } from 'react';
import {
  GetAutostartEnabled, SetAutostartEnabled,
  GetLoggingEnabled, SetLoggingEnabled, GetLogContents,
} from '../../wailsjs/go/main/App';
import { Toggle } from './Toggle';
import { useSoundManager } from '../hooks/useSoundManager';
import { useWebhookPort } from '../hooks/useWebhookPort';

export function Settings() {
  const [autostart, setAutostart] = useState(false);
  const [logging, setLogging] = useState(false);
  const [logContents, setLogContents] = useState('');
  const [showLogs, setShowLogs] = useState(false);
  const { sounds, previewSound, uploadSound, deleteSound } = useSoundManager();
  const { configuredPort, runningPort, isDirty, restarting, error: portError, updatePort, restartServer } = useWebhookPort();
  const [portInput, setPortInput] = useState(String(configuredPort));

  useEffect(() => {
    setPortInput(String(configuredPort));
  }, [configuredPort]);

  useEffect(() => {
    GetAutostartEnabled().then(setAutostart).catch(console.error);
    GetLoggingEnabled().then(setLogging).catch(console.error);
  }, []);

  const handleAutostartToggle = async () => {
    try {
      await SetAutostartEnabled(!autostart);
      setAutostart(!autostart);
    } catch (err) {
      console.error('Failed to toggle autostart:', err);
    }
  };

  const handleLoggingToggle = async () => {
    try {
      await SetLoggingEnabled(!logging);
      setLogging(!logging);
    } catch (err) {
      console.error('Failed to toggle logging:', err);
    }
  };

  const handleShowLogs = async () => {
    if (!showLogs) {
      try {
        const contents = await GetLogContents();
        setLogContents(contents);
      } catch (err) {
        console.error('Failed to get log contents:', err);
      }
    }
    setShowLogs(!showLogs);
  };

  const customSounds = sounds.filter(s => !s.bundled);

  return (
    <div className="p-6 space-y-6 max-w-lg">
      <h2 className="text-lg font-semibold text-white">Settings</h2>

      <div className="space-y-4">
        <div className="flex items-center justify-between py-3 border-b border-slate-700">
          <div>
            <h3 className="text-sm font-medium text-white">Start on login</h3>
            <p className="text-xs text-slate-400 mt-0.5">Automatically start when you log in</p>
          </div>
          <Toggle checked={autostart} onChange={handleAutostartToggle} />
        </div>

        <div className="flex items-center justify-between py-3 border-b border-slate-700">
          <div>
            <h3 className="text-sm font-medium text-white">Minimize to tray on close</h3>
            <p className="text-xs text-slate-400 mt-0.5">App continues running in the background</p>
          </div>
          <span className="text-xs text-indigo-400 bg-indigo-500/10 px-2 py-1 rounded">Always on</span>
        </div>

        <div className="flex items-center justify-between py-3 border-b border-slate-700">
          <div>
            <h3 className="text-sm font-medium text-white">Enable logging</h3>
            <p className="text-xs text-slate-400 mt-0.5">Write events to log file</p>
          </div>
          <Toggle checked={logging} onChange={handleLoggingToggle} />
        </div>

        <div className="py-3 border-b border-slate-700">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="text-sm font-medium text-white">Webhook port</h3>
              <p className="text-xs text-slate-400 mt-0.5">
                Running on port {runningPort}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <input
                type="number"
                min={1}
                max={65535}
                value={portInput}
                onChange={e => setPortInput(e.target.value)}
                onBlur={() => {
                  const num = parseInt(portInput, 10);
                  if (!isNaN(num) && num >= 1 && num <= 65535 && num !== configuredPort) {
                    updatePort(num);
                  } else {
                    setPortInput(String(configuredPort));
                  }
                }}
                onKeyDown={e => {
                  if (e.key === 'Enter') (e.target as HTMLInputElement).blur();
                }}
                className="w-24 px-2 py-1 bg-slate-700 border border-slate-600 rounded text-sm text-white text-right focus:outline-none focus:border-indigo-500"
              />
              {isDirty && (
                <button
                  onClick={restartServer}
                  disabled={restarting}
                  className="px-3 py-1 bg-indigo-500 hover:bg-indigo-400 disabled:opacity-50 disabled:cursor-not-allowed rounded text-xs text-white transition-colors"
                >
                  {restarting ? 'Restarting...' : 'Restart Server'}
                </button>
              )}
            </div>
          </div>
          {portError && (
            <p className="text-xs text-red-400 mt-1">{portError}</p>
          )}
        </div>

        {logging && (
          <div>
            <button
              onClick={handleShowLogs}
              className="text-sm text-indigo-400 hover:text-indigo-300 transition-colors"
            >
              {showLogs ? 'Hide logs' : 'View recent logs'}
            </button>
            {showLogs && (
              <pre className="mt-3 p-3 bg-slate-800 rounded-lg text-xs text-slate-300 max-h-48 overflow-y-auto font-mono whitespace-pre-wrap">
                {logContents || 'No log entries yet'}
              </pre>
            )}
          </div>
        )}
      </div>

      {/* Manage Sounds Section */}
      <div className="pt-2">
        <h2 className="text-lg font-semibold text-white mb-4">Manage Sounds</h2>
        <p className="text-xs text-slate-400 mb-3">Upload custom audio files to use as notification sounds.</p>

        <button
          onClick={uploadSound}
          className="w-full px-3 py-2 bg-indigo-500/20 border border-indigo-500/30 rounded-lg text-sm text-indigo-300 hover:bg-indigo-500/30 transition-colors mb-3"
        >
          + Upload Sound
        </button>

        {customSounds.length > 0 ? (
          <div className="space-y-2">
            {customSounds.map(sound => (
              <div key={sound.name} className="flex items-center gap-2 px-3 py-2 bg-slate-700/50 rounded-lg">
                <span className="flex-1 text-sm text-slate-300 truncate">{sound.name}</span>
                <button
                  onClick={() => previewSound(sound.name)}
                  className="px-2 py-1 text-slate-400 hover:text-white text-sm"
                  title="Preview"
                >
                  &#9654;
                </button>
                <button
                  onClick={() => deleteSound(sound.name)}
                  className="px-2 py-1 text-slate-400 hover:text-red-400 text-sm"
                  title="Delete"
                >
                  &#128465;
                </button>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-xs text-slate-500 text-center py-3">No custom sounds uploaded yet</p>
        )}
      </div>
    </div>
  );
}
