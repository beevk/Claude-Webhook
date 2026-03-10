import { useState, useEffect } from 'react';
import {
  GetAutostartEnabled, SetAutostartEnabled,
  GetLoggingEnabled, SetLoggingEnabled, GetLogContents,
  GetAvailableSounds, PreviewSound, UploadCustomSound, RemoveCustomSound
} from '../../wailsjs/go/main/App';

interface SoundInfo {
  name: string;
  bundled: boolean;
}

export function Settings() {
  const [autostart, setAutostart] = useState(false);
  const [logging, setLogging] = useState(false);
  const [logContents, setLogContents] = useState('');
  const [showLogs, setShowLogs] = useState(false);
  const [sounds, setSounds] = useState<SoundInfo[]>([]);

  const loadSounds = () => {
    GetAvailableSounds().then(result => setSounds(result || [])).catch(console.error);
  };

  useEffect(() => {
    GetAutostartEnabled().then(setAutostart).catch(console.error);
    GetLoggingEnabled().then(setLogging).catch(console.error);
    loadSounds();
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

  const handleUploadSound = async () => {
    try {
      const filename = await UploadCustomSound();
      if (filename) {
        loadSounds();
      }
    } catch (err) {
      console.error('Failed to upload sound:', err);
    }
  };

  const handlePreviewSound = async (name: string) => {
    try {
      await PreviewSound(name);
    } catch (err) {
      console.error('Failed to preview sound:', err);
    }
  };

  const handleDeleteSound = async (name: string) => {
    try {
      await RemoveCustomSound(name);
      loadSounds();
    } catch (err) {
      console.error('Failed to delete sound:', err);
    }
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
          <button
            onClick={handleAutostartToggle}
            className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors ${
              autostart ? 'bg-indigo-500' : 'bg-slate-600'
            }`}
          >
            <span
              className={`inline-block h-4 w-4 rounded-full bg-white transition-transform ${
                autostart ? 'translate-x-6' : 'translate-x-1'
              }`}
            />
          </button>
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
          <button
            onClick={handleLoggingToggle}
            className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors ${
              logging ? 'bg-indigo-500' : 'bg-slate-600'
            }`}
          >
            <span
              className={`inline-block h-4 w-4 rounded-full bg-white transition-transform ${
                logging ? 'translate-x-6' : 'translate-x-1'
              }`}
            />
          </button>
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
          onClick={handleUploadSound}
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
                  onClick={() => handlePreviewSound(sound.name)}
                  className="px-2 py-1 text-slate-400 hover:text-white text-sm"
                  title="Preview"
                >
                  &#9654;
                </button>
                <button
                  onClick={() => handleDeleteSound(sound.name)}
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
