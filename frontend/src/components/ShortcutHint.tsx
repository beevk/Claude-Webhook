import { useAltKey } from '../contexts/AltKeyContext';

interface ShortcutHintProps {
  shortcutKey: string;
}

export function ShortcutHint({ shortcutKey }: ShortcutHintProps) {
  const altPressed = useAltKey();

  if (!altPressed) return null;

  return (
    <span className="bg-amber-500/20 text-amber-300 border border-amber-500/40 rounded font-mono text-[10px] px-1.5 py-0.5">
      Alt+{shortcutKey}
    </span>
  );
}
