import { useState, useEffect, useCallback } from 'react';
import { GetAvailableSounds, PreviewSound, UploadCustomSound, RemoveCustomSound } from '../../wailsjs/go/main/App';
import type { SoundInfo } from '../types';

export function useSoundManager() {
  const [sounds, setSounds] = useState<SoundInfo[]>([]);

  const loadSounds = useCallback(() => {
    GetAvailableSounds().then(result => setSounds(result || [])).catch(console.error);
  }, []);

  useEffect(() => { loadSounds(); }, [loadSounds]);

  const previewSound = useCallback(async (name: string) => {
    try { await PreviewSound(name); } catch (err) { console.error('Failed to preview sound:', err); }
  }, []);

  const uploadSound = useCallback(async () => {
    try {
      const filename = await UploadCustomSound();
      if (filename) { loadSounds(); return filename; }
      return null;
    } catch (err) { console.error('Failed to upload sound:', err); return null; }
  }, [loadSounds]);

  const deleteSound = useCallback(async (filename: string) => {
    try { await RemoveCustomSound(filename); loadSounds(); } catch (err) { console.error('Failed to delete sound:', err); }
  }, [loadSounds]);

  return { sounds, loadSounds, previewSound, uploadSound, deleteSound };
}
