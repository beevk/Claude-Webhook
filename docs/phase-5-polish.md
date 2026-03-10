# Phase 5: Polish -- Logging, Error Handling, Final Touches

## Goal

Production-quality error handling, configurable logging, and UI polish.

## Steps

### 5.1 Logging System

Create `internal/logger/logger.go`:

- Writes to `~/.local/share/claude-hooks-listener/app.log`
- Log levels: INFO, WARN, ERROR
- Configurable: enable/disable via config
- Simple implementation using Go's `log` package with a custom writer
- Log rotation: truncate when file exceeds 5MB
- Bound methods: `GetLoggingEnabled()`, `SetLoggingEnabled()`, `GetLogContents()` (last 100 lines)

```go
type Logger struct {
    enabled bool
    file    *os.File
    mu      sync.Mutex
}

func (l *Logger) Log(level, message string) {
    if !l.enabled { return }
    l.mu.Lock()
    defer l.mu.Unlock()
    fmt.Fprintf(l.file, "[%s] %s: %s\n",
        time.Now().Format(time.RFC3339), level, message)
}
```

### 5.2 Error Handling

- **HTTP server**: return proper status codes (200 success, 400 bad JSON, 404 unknown route)
- **Sound playback**: if `paplay` fails, log error, do not crash
- **Config file**: if corrupted, log error and recreate with defaults
- **Bound methods**: return errors as strings to the frontend (Wails convention)

### 5.3 UI Polish

- Icons for each of the 11 event types
- Semantic colors: green (enabled), gray (disabled), red (failures), blue (info)
- Footer showing server status ("Listening on port 3067" with green dot)
- "Logs" section in settings: recent log entries + enable/disable toggle
- Responsive layout adjustments

### 5.4 Build and Package

```bash
wails build
```

- Output: `build/bin/claude-hooks-listener` (self-contained binary with embedded frontend + sounds)
- Create a simple install script that copies the binary and sets up initial config

## Verification

1. Full end-to-end: start app, send multiple event types via curl, confirm sounds play and events appear
2. Disable a hook, send its event type -- no sound, event still logged if logging enabled
3. Change a sound, confirm new sound plays
4. Close window, send event -- sound still plays from background
5. Check log file contents match expected output
6. Disable logging, confirm no new entries written
7. `wails build` succeeds and the binary runs standalone

## Files Created/Modified

| File | Action |
|------|--------|
| `internal/logger/logger.go` | New -- logging system |
| `app.go` | Add logging bound methods, error handling |
| `internal/server/server.go` | Add proper HTTP error responses |
| `internal/audio/player.go` | Add error handling, fallback logic |
| `internal/config/config.go` | Add corruption recovery |
| `frontend/src/components/Settings.tsx` | Add logging toggle, log viewer |
| `frontend/src/App.tsx` | Add footer with server status |
