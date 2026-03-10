# Code Review — Claude Hook Listener

## Bugs & Correctness Issues

### 1. `useEventFeed.ts` — `.reverse()` mutates in place
**File:** `frontend/src/hooks/useEventFeed.ts:15`

```ts
setEvents(existing.reverse());
```

`Array.reverse()` mutates the original array and returns a reference to it. While the Wails binding returns a new array so this won't corrupt shared state *today*, it's a footgun — if the return value is ever cached or reused, you'll get a subtle mutation bug. Use `[...existing].reverse()` or `.toReversed()`.

---

### 2. `logger.go` — Log file opened without `O_APPEND`, data loss on rotation
**File:** `internal/logger/logger.go:51`

```go
f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY, 0644)
```

Missing `os.O_APPEND`. Without it, the file position starts at offset 0 each time logging is re-enabled, silently overwriting previous log entries. The `f.Seek(0, 2)` on line 55 is a workaround, but there's a TOCTOU race — another process could write between `OpenFile` and `Seek`. Just use `O_APPEND`.

Additionally, `Truncate(0)` + `Seek(0, 0)` for log rotation (line 84-85) loses all historical logs instantly. A proper rotation would rename the old file first (`app.log` → `app.log.1`) before starting fresh.

---

### 3. `config.go` — Silent failure on unknown event types
**File:** `internal/config/config.go:119-121`

```go
hc, ok := cm.data.Hooks[eventType]
if !ok {
    return nil // silently ignores unknown event type
}
```

Both `SetHookEnabled` and `SetHookSound` return `nil` (no error) when the event type doesn't exist. The caller has no way to know the operation was a no-op. Should return an error like `fmt.Errorf("unknown event type: %s", eventType)`.

---

### 4. `server.go` — No request body size limit
**File:** `internal/server/server.go:59`

```go
json.NewDecoder(r.Body).Decode(&event)
```

The HTTP handler reads an unbounded request body. A malicious or buggy client could send a multi-GB payload and exhaust memory. Wrap with `http.MaxBytesReader`:

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
```

---

### 5. `app.go` — Event buffer slice leak
**File:** `app.go:123-126`

```go
if len(a.events) >= maxRecentEvents {
    a.events = a.events[1:]
}
a.events = append(a.events, event)
```

Slicing `a.events[1:]` doesn't free the underlying array element at index 0 — the backing array keeps growing while the old events are never GC'd. Over time this leaks memory. Use a ring buffer or explicitly copy:

```go
copy(a.events, a.events[1:])
a.events[len(a.events)-1] = event
```

---

### 6. `tray.go` — Shell injection in GNOME D-Bus fallback
**File:** `internal/tray/tray.go:72`

```go
script := `global.get_window_actors().find(a => a.meta_window.title === '` + windowTitle + `')?.meta_window.activate(...)`
```

`windowTitle` is a constant so this is safe today, but the pattern is dangerous — if `windowTitle` ever becomes dynamic (e.g., includes the session name), it becomes a shell/JS injection vector. Prefer parameterized invocation or at minimum add a comment documenting the safety assumption.

---

## Bad Patterns

### 7. Duplicated `SoundInfo` interface
**Files:** `frontend/src/components/Settings.tsx:8-11` and `frontend/src/components/SoundPicker.tsx:4-7`

The `SoundInfo` interface is defined identically in both files instead of being shared from `types/index.ts`. This is a DRY violation and will drift over time.

---

### 8. Duplicated toggle switch markup
**Files:** `Settings.tsx` (3 times) and `HookCard.tsx` (1 time)

The toggle switch UI (the `h-6 w-11 rounded-full` button with the sliding dot) is copy-pasted 4 times across the codebase. Extract a `<Toggle checked={} onChange={} />` component.

---

### 9. Duplicated sound management logic
**Files:** `Settings.tsx` and `SoundPicker.tsx`

Both components independently call `GetAvailableSounds`, `PreviewSound`, `UploadCustomSound`, and `RemoveCustomSound` with nearly identical handler functions. This should be a shared hook (e.g., `useSoundManager`).

---

### 10. `useEventFeed.ts` — `clearEvents` is not stable
**File:** `frontend/src/hooks/useEventFeed.ts:30`

```ts
const clearEvents = () => setEvents([]);
```

This creates a new function reference on every render, which means any component receiving it as a prop or any `useMemo` depending on it will recompute unnecessarily. Wrap in `useCallback`.

This directly impacts `App.tsx:30` where `clearEvents` is a dependency of the `shortcuts` `useMemo` — right now the shortcuts array is recreated on every render, defeating the memoization.

---

### 11. `app.go` — `startup()` exits early on non-critical failures
**File:** `app.go:63-76`

If the config or audio player fails to initialize, `startup()` returns immediately, leaving the webhook server and tray uninitialized. The app appears to run but is completely non-functional with no user-visible error. At minimum, the UI should display an error state. Consider degraded-mode operation (e.g., server still runs, just no sound).

---

### 12. `audio/player.go` — Default sound is nondeterministic
**File:** `internal/audio/player.go:77`

```go
if p.defaultSound == "" {
    p.defaultSound = entry.Name()
}
```

`ReadDir` returns entries in directory order, which is filesystem-dependent. The "default" sound is whichever file happens to sort first. Should be explicitly configured (e.g., `start.mp3`).

---

### 13. `audio/player.go` — Fire-and-forget goroutine for `cmd.Wait()`
**File:** `internal/audio/player.go:113`

```go
if err := cmd.Start(); err != nil {
    return err
}
go cmd.Wait()
```

The goroutine leak is minor since `Wait()` will return when the process exits, but errors from `Wait()` are silently discarded. If the process crashes or is killed, there's no logging. Also, there's no mechanism to cancel playback if a new sound needs to play (overlapping sounds).

---

### 14. `config.go` — `ensureAllEventTypes()` called but never saved
**File:** `internal/config/config.go:63-64`

```go
cm.ensureAllEventTypes()
return nil
```

When loading an existing config file, new event types are added in memory but never persisted. The next time the app starts, `ensureAllEventTypes` runs again. Should call `cm.saveUnsafe()` after ensuring new types.

---

## Unused / Dead Code

### 15. `useHookConfigs.ts` — `refetch` is exported but never used
**File:** `frontend/src/hooks/useHookConfigs.ts:50`

```ts
return { configs, loading, toggleHook, changeSound, refetch: fetchConfigs };
```

`refetch` is never called anywhere in the codebase. Remove it or use it.

---

### 16. `logger.go` — `Warn` method is never called
**File:** `internal/logger/logger.go:91`

```go
func (l *Logger) Warn(message string) { l.Log("WARN", message) }
```

No code in the project calls `Warn()`. Only `Info` and `Error` are used.

---

## Security

### 17. `server.go` — No CORS or localhost binding
**File:** `internal/server/server.go:32`

```go
Addr: fmt.Sprintf(":%d", port),
```

The server binds to `0.0.0.0` (all interfaces), meaning any device on the network can send events. Should bind to `127.0.0.1` only:

```go
Addr: fmt.Sprintf("127.0.0.1:%d", port),
```

---

### 18. `server.go` — No authentication on webhook endpoint
**File:** `internal/server/server.go:52`

Anyone who can reach port 3067 can inject fake events. For a local-only tool this is low risk, but consider a shared secret or at minimum validate `Origin`/`Host` headers.

---

## Frontend Architecture

### 19. No error boundaries
The app has no React error boundary. If any component throws during render, the entire app white-screens with no recovery path.

---

### 20. Settings state not synced with backend on re-open
**File:** `frontend/src/components/Settings.tsx:24-28`

Settings fetches autostart/logging state once on mount. If the user toggles a setting, closes Settings, then reopens it, the state is stale (comes from a new mount, re-fetching). This works by accident — but if the backend state changes externally (e.g., `.desktop` file deleted manually), the UI shows wrong state until the app restarts.

---

### 21. `EventFeed.tsx` — Event deduplication relies on index
**File:** `frontend/src/components/EventFeed.tsx:135`

```tsx
key={`${event.timestamp}-${i}`}
```

Using array index `i` in the key means React can't correctly reconcile when events are prepended (which is exactly what happens). If two events arrive in the same second, they'll have the same timestamp and adjacent indices, potentially causing render glitches. Add a unique ID to events on the backend.

---

## Performance

### 22. `logger.go` — `GetContents` reads entire file into memory
**File:** `internal/logger/logger.go:98`

```go
data, err := os.ReadFile(l.filePath)
```

For a 5MB log file, this allocates 5MB, converts to string, then splits into lines — all while holding the mutex, blocking all logging. Use `bufio.Scanner` reading from the end, or maintain a ring buffer of recent lines in memory.

---

### 23. `config.go` — Writes entire config to disk on every toggle
**File:** `internal/config/config.go:124`

Every call to `SetHookEnabled` or `SetHookSound` serializes and writes the full config. Under rapid toggling, this causes unnecessary disk I/O. Consider debouncing writes or batching.

---

## Summary

| Category | Count |
|----------|-------|
| Bugs / correctness | 6 |
| Bad patterns | 8 |
| Unused code | 2 |
| Security | 2 |
| Performance | 2 |
| **Total** | **20** |

The codebase is clean and well-organized for its size. The most impactful issues to fix are: binding the server to localhost (#17), adding a request body size limit (#4), extracting the duplicated `SoundInfo` type (#7), and wrapping `clearEvents` in `useCallback` (#10) since it actively breaks the keyboard shortcuts memoization.
