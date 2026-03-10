# Phase 2: Backend -- HTTP Server, Event Handling, Sound Playback

## Goal

The Go backend can receive webhook POST requests on port 3067, parse event payloads, store event state, play sounds, and expose methods to the frontend via Wails bindings.

## Steps

### 2.1 Define Data Models

Create `internal/models/event.go`:

```go
package models

type HookEvent struct {
    AgentID   string                 `json:"agentId"`
    EventType string                 `json:"eventType"`
    Timestamp int64                  `json:"timestamp"`
    Data      map[string]interface{} `json:"data"`
}

type HookConfig struct {
    EventType   string `json:"eventType"`
    DisplayName string `json:"displayName"`
    Enabled     bool   `json:"enabled"`
    SoundFile   string `json:"soundFile"` // custom sound path, empty = default
}
```

The 11 event types:
- `tool_use`, `tool_result`, `tool_failure`
- `thinking_start`, `thinking_end`
- `permission_request`, `notification`
- `session_start`, `session_end`
- `subagent_complete`, `compact_start`

### 2.2 Create Config Manager

Create `internal/config/config.go`:

- Reads/writes JSON config at `~/.config/claude-hooks-listener/config.json`
- Stores `map[string]HookConfig` for all 11 event types
- On first run, initializes all events as enabled with default sounds
- Methods: `Load()`, `Save()`, `GetHookConfig(eventType)`, `SetHookEnabled(eventType, bool)`, `SetHookSound(eventType, path)`
- Thread-safe with `sync.RWMutex`

### 2.3 Create Sound Player

Create `internal/audio/player.go`:

- Uses `exec.Command("paplay", filePath)` for sound playback (pre-installed on Ubuntu)
- Falls back to embedded default sound if path is empty or invalid
- On startup, extracts embedded default sounds to `~/.cache/claude-hooks-listener/sounds/`
- Non-blocking: fire-and-forget via `cmd.Start()` (not `cmd.Run()`)

### 2.4 Create HTTP Webhook Server

Create `internal/server/server.go`:

- Starts `net/http` server on `:3067`
- Route: `POST /hooks/agent-event`
- Handler: parse JSON body into `HookEvent`, look up config, if enabled play sound, emit event via callback
- Runs in a goroutine started from `App.startup()`
- Graceful shutdown via context cancellation

This HTTP server is **separate** from Wails' internal asset server.

### 2.5 Wire Into App Struct

Modify `app.go` to become the central coordinator:

```go
type App struct {
    ctx    context.Context
    config *config.ConfigManager
    server *server.WebhookServer
    player *audio.Player
    events []models.HookEvent // recent events (ring buffer)
    mu     sync.RWMutex
}
```

Bound methods exposed to frontend via `wailsjs`:

| Method | Purpose |
|--------|---------|
| `GetAllHookConfigs() []HookConfig` | Return all 11 hook configs for the UI |
| `SetHookEnabled(eventType, enabled)` | Toggle a hook on/off |
| `SetHookSound(eventType, soundPath)` | Set custom sound for a hook |
| `GetRecentEvents() []HookEvent` | Return recent events for display |
| `GetAvailableSounds() []string` | List sound files in sounds directory |
| `PreviewSound(soundPath)` | Play a sound for preview |

### 2.6 Event Notification to Frontend

Use Wails runtime events to push real-time updates:

```go
import "github.com/wailsapp/wails/v2/pkg/runtime"

func (a *App) onEventReceived(event models.HookEvent) {
    runtime.EventsEmit(a.ctx, "hook-event", event)
}
```

Frontend subscribes via `EventsOn("hook-event", callback)` from `@wailsjs/runtime`.

## Verification

1. Run `wails dev`
2. Send test event via curl:
   ```bash
   curl -X POST http://localhost:3067/hooks/agent-event \
     -H "Content-Type: application/json" \
     -d '{"agentId":"test","eventType":"notification","timestamp":1234567890,"data":{}}'
   ```
3. Confirm: sound plays, event logged in console
4. Call bound methods from browser dev console to verify bindings work

## Files Created/Modified

| File | Action |
|------|--------|
| `internal/models/event.go` | New -- data types |
| `internal/config/config.go` | New -- persistent config |
| `internal/audio/player.go` | New -- sound playback |
| `internal/server/server.go` | New -- HTTP webhook server |
| `app.go` | Major rewrite -- fields, bound methods, lifecycle |
| `main.go` | Minor edits -- pass config/options |
