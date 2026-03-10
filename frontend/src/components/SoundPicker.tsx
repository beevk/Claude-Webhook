import { useState, useEffect } from 'react';
import { GetAvailableSounds, PreviewSound, UploadCustomSound, RemoveCustomSound } from '../../wailsjs/go/main/App';

interface SoundInfo {
  name: string;
  bundled: boolean;
}

interface SoundPickerProps {
  eventType: string;
  currentSound: string;
  onClose: () => void;
  onSoundChanged: (eventType: string, soundFile: string) => void;
}

export function SoundPicker({ eventType, currentSound, onClose, onSoundChanged }: SoundPickerProps) {
  const [sounds, setSounds] = useState<SoundInfo[]>([]);
  const [selected, setSelected] = useState(currentSound);

  const loadSounds = () => {
    GetAvailableSounds().then(result => setSounds(result || [])).catch(console.error);
  };

  useEffect(() => {
    loadSounds();
  }, []);

  const handlePreview = async (sound: string) => {
    try {
      await PreviewSound(sound);
    } catch (err) {
      console.error('Failed to preview sound:', err);
    }
  };

  const handleSelect = async (sound: string) => {
    try {
      setSelected(sound);
      onSoundChanged(eventType, sound);
      onClose();
    } catch (err) {
      console.error('Failed to set sound:', err);
    }
  };

  const handleUseDefault = async () => {
    try {
      setSelected('');
      onSoundChanged(eventType, '');
      onClose();
    } catch (err) {
      console.error('Failed to reset sound:', err);
    }
  };

  const handleUpload = async () => {
    try {
      const filename = await UploadCustomSound();
      if (filename) {
        loadSounds();
        setSelected(filename);
        onSoundChanged(eventType, filename);
      }
    } catch (err) {
      console.error('Failed to upload sound:', err);
    }
  };

  const handleDelete = async (filename: string) => {
    try {
      await RemoveCustomSound(filename);
      loadSounds();
      if (selected === filename) {
        setSelected('');
        onSoundChanged(eventType, '');
      }
    } catch (err) {
      console.error('Failed to delete sound:', err);
    }
  };

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50" onClick={onClose}>
      <div className="bg-slate-800 rounded-xl border border-slate-700 p-6 w-80 max-h-96 overflow-y-auto" onClick={e => e.stopPropagation()}>
        <h3 className="text-lg font-semibold text-white mb-4">Choose Sound</h3>
        <div className="space-y-2">
          <button
            onClick={handleUseDefault}
            className={`w-full flex items-center justify-between px-3 py-2 rounded-lg text-sm transition-colors ${
              selected === '' ? 'bg-indigo-500/20 border border-indigo-500/50 text-white' : 'bg-slate-700/50 text-slate-300 hover:bg-slate-700'
            }`}
          >
            <span>Default sound</span>
          </button>
          {sounds.filter(s => s.bundled).map(sound => (
            <div key={sound.name} className="flex items-center gap-2">
              <button
                onClick={() => handleSelect(sound.name)}
                className={`flex-1 text-left px-3 py-2 rounded-lg text-sm transition-colors ${
                  selected === sound.name ? 'bg-indigo-500/20 border border-indigo-500/50 text-white' : 'bg-slate-700/50 text-slate-300 hover:bg-slate-700'
                }`}
              >
                {sound.name}
              </button>
              <button
                onClick={() => handlePreview(sound.name)}
                className="px-2 py-2 text-slate-400 hover:text-white text-sm"
                title="Preview"
              >
                &#9654;
              </button>
            </div>
          ))}
          {sounds.some(s => !s.bundled) && (
            <>
              <div className="border-t border-slate-700 my-2 pt-2">
                <span className="text-xs text-slate-500 uppercase tracking-wide">Custom Sounds</span>
              </div>
              {sounds.filter(s => !s.bundled).map(sound => (
                <div key={sound.name} className="flex items-center gap-2">
                  <button
                    onClick={() => handleSelect(sound.name)}
                    className={`flex-1 text-left px-3 py-2 rounded-lg text-sm transition-colors ${
                      selected === sound.name ? 'bg-indigo-500/20 border border-indigo-500/50 text-white' : 'bg-slate-700/50 text-slate-300 hover:bg-slate-700'
                    }`}
                  >
                    {sound.name}
                  </button>
                  <button
                    onClick={() => handlePreview(sound.name)}
                    className="px-2 py-2 text-slate-400 hover:text-white text-sm"
                    title="Preview"
                  >
                    &#9654;
                  </button>
                  <button
                    onClick={() => handleDelete(sound.name)}
                    className="px-2 py-2 text-slate-400 hover:text-red-400 text-sm"
                    title="Delete"
                  >
                    &#128465;
                  </button>
                </div>
              ))}
            </>
          )}
        </div>
        <button
          onClick={handleUpload}
          className="mt-3 w-full px-3 py-2 bg-indigo-500/20 border border-indigo-500/30 rounded-lg text-sm text-indigo-300 hover:bg-indigo-500/30 transition-colors"
        >
          + Upload Custom Sound
        </button>
        <button
          onClick={onClose}
          className="mt-2 w-full px-3 py-2 bg-slate-700 rounded-lg text-sm text-slate-300 hover:bg-slate-600 transition-colors"
        >
          Cancel
        </button>
      </div>
    </div>
  );
}
