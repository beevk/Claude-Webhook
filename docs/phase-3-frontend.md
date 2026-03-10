# Phase 3: Frontend -- React UI with TailwindCSS

## Goal

A polished single-page UI showing all hook events, their enabled/disabled state, sound selection, and a live event feed.

## Steps

### 3.1 Project Structure

```
frontend/src/
  components/
    HookCard.tsx          # Single hook event config card
    HookList.tsx          # Grid of all hook cards
    EventFeed.tsx         # Live feed of received events
    SoundPicker.tsx       # Dropdown/dialog to pick sound
    Header.tsx            # App header with title
  hooks/
    useHookConfigs.ts     # Fetch and manage hook configs via Wails bindings
    useEventFeed.ts       # Subscribe to real-time events via Wails EventsOn
  types/
    index.ts              # TypeScript interfaces matching Go models
  App.tsx                 # Main layout
  main.tsx                # Entry point
  style.css               # Tailwind imports + custom styles
```

### 3.2 TypeScript Types

```typescript
// types/index.ts
interface HookConfig {
  eventType: string;
  displayName: string;
  enabled: boolean;
  soundFile: string;
}

interface HookEvent {
  agentId: string;
  eventType: string;
  timestamp: number;
  data: Record<string, unknown>;
}
```

### 3.3 Key Components

**HookCard.tsx**
- Displays a single hook type with icon and display name
- Toggle switch for enabled/disabled (calls `SetHookEnabled` binding)
- Current sound name with a change button (opens SoundPicker)
- Enabled cards: full color; disabled cards: grayed out, reduced opacity

**HookList.tsx**
- Responsive CSS Grid of HookCard components
- Fetches configs on mount via `GetAllHookConfigs()`

**SoundPicker.tsx**
- Modal or dropdown listing available sounds from `GetAvailableSounds()`
- "Preview" button per sound (calls `PreviewSound`)
- "Use Default" option
- Calls `SetHookSound` on selection

**EventFeed.tsx**
- Scrollable list of last N events received in real-time
- Uses `EventsOn("hook-event", ...)` from `@wailsjs/runtime/runtime`
- Shows timestamp, event type badge, and agent ID

**Header.tsx**
- App title and branding

**App.tsx**
- Layout: Header at top, HookList as main content, collapsible EventFeed panel at bottom

### 3.4 Wails Binding Imports

After `wails dev` or `wails generate module`, bindings appear at:

```
frontend/wailsjs/go/main/App.js
frontend/wailsjs/go/main/App.d.ts
frontend/wailsjs/go/models.ts
frontend/wailsjs/runtime/runtime.js
```

Import pattern:
```typescript
import { GetAllHookConfigs, SetHookEnabled } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';
```

### 3.5 Event Type Display Names

| eventType | Display Name | Category |
|-----------|-------------|----------|
| `tool_use` | Tool Use | Tools |
| `tool_result` | Tool Result | Tools |
| `tool_failure` | Tool Failure | Tools |
| `thinking_start` | Thinking Start | Session |
| `thinking_end` | Thinking End | Session |
| `permission_request` | Permission Request | Security |
| `notification` | Notification | General |
| `session_start` | Session Start | Session |
| `session_end` | Session End | Session |
| `subagent_complete` | Subagent Complete | Agents |
| `compact_start` | Compact Start | System |

## Verification

1. `wails dev` -- UI shows all 11 hook types in a grid
2. Toggle hooks on/off, verify config file updates at `~/.config/claude-hooks-listener/config.json`
3. Change a sound, preview it
4. Send a curl POST, confirm the event appears in EventFeed in real-time

## Files Created/Modified

| File | Action |
|------|--------|
| `frontend/src/App.tsx` | Rewrite with layout |
| `frontend/src/style.css` | Tailwind base + custom |
| `frontend/src/components/HookCard.tsx` | New |
| `frontend/src/components/HookList.tsx` | New |
| `frontend/src/components/EventFeed.tsx` | New |
| `frontend/src/components/SoundPicker.tsx` | New |
| `frontend/src/components/Header.tsx` | New |
| `frontend/src/hooks/useHookConfigs.ts` | New |
| `frontend/src/hooks/useEventFeed.ts` | New |
| `frontend/src/types/index.ts` | New |
