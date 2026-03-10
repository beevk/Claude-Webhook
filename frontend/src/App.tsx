import { useState, useEffect, useMemo } from 'react';
import './style.css';
import { Header } from './components/Header';
import { HookList } from './components/HookList';
import { EventFeed } from './components/EventFeed';
import { SoundPicker } from './components/SoundPicker';
import { Settings } from './components/Settings';
import { useHookConfigs } from './hooks/useHookConfigs';
import { useEventFeed } from './hooks/useEventFeed';
import { useAltKeyPressed } from './hooks/useAltKeyPressed';
import { useKeyboardShortcuts } from './hooks/useKeyboardShortcuts';
import { AltKeyContext } from './contexts/AltKeyContext';
import { GetServerStatus } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

function App() {
  const { configs, loading, toggleHook, changeSound } = useHookConfigs();
  const { events, clearEvents } = useEventFeed();
  const [runningPort, setRunningPort] = useState(3067);

  useEffect(() => {
    GetServerStatus().then(s => setRunningPort(s.port as number)).catch(() => {});
    const unsubscribe = EventsOn('server-restarted', (port: number) => {
      setRunningPort(port);
    });
    return unsubscribe;
  }, []);
  const [feedExpanded, setFeedExpanded] = useState(false);
  const [panelHeight, setPanelHeight] = useState(192);
  const [showSettings, setShowSettings] = useState(false);
  const [soundPickerFor, setSoundPickerFor] = useState<string | null>(null);

  const altPressed = useAltKeyPressed();

  const shortcuts = useMemo(() => [
    { key: 's', action: () => setShowSettings(p => !p) },
    { key: 'e', action: () => setFeedExpanded(p => !p) },
    { key: 'c', action: () => clearEvents() },
    {
      key: 'Escape',
      altKey: false,
      action: () => {
        setSoundPickerFor(null);
        setShowSettings(false);
      },
    },
  ], [clearEvents]);

  useKeyboardShortcuts(shortcuts);

  const currentConfig = soundPickerFor
    ? configs.find(c => c.eventType === soundPickerFor)
    : null;

  return (
    <AltKeyContext.Provider value={altPressed}>
      <div className="flex flex-col h-screen bg-slate-900 text-white">
        <Header
          onSettingsClick={() => setShowSettings(!showSettings)}
          showSettings={showSettings}
        />

        <main className="flex-1 overflow-y-auto">
          {showSettings ? (
            <Settings />
          ) : (
            <HookList
              configs={configs}
              loading={loading}
              onToggle={toggleHook}
              onSoundChange={setSoundPickerFor}
            />
          )}
        </main>

        <EventFeed
          events={events}
          expanded={feedExpanded}
          onToggle={() => setFeedExpanded(!feedExpanded)}
          onClear={clearEvents}
          panelHeight={panelHeight}
          onHeightChange={setPanelHeight}
        />

        <footer className="px-6 py-2 border-t border-slate-700 flex items-center gap-2 text-xs text-slate-500">
          <span className="w-2 h-2 bg-green-500 rounded-full" />
          Listening on port {runningPort}
        </footer>

        {soundPickerFor && currentConfig && (
          <SoundPicker
            eventType={soundPickerFor}
            currentSound={currentConfig.soundFile}
            onClose={() => setSoundPickerFor(null)}
            onSoundChanged={changeSound}
          />
        )}
      </div>
    </AltKeyContext.Provider>
  );
}

export default App;
