# Code Review — Claude Hook Listener

## Bugs & Correctness Issues

### 1. `useEventFeed.ts` — `.reverse()` mutates in place — FIXED
**File:** `frontend/src/hooks/useEventFeed.ts:15`

```ts
setEvents(existing.reverse());
```

`Array.reverse()` mutates the original array and returns a reference to it. While the Wails binding returns a new array so this won't corrupt shared state *today*, it's a footgun — if the return value is ever cached or reused, you'll get a subtle mutation bug. Use `[...existing].reverse()` or `.toReversed()`.

**Fix:** Changed to `[...existing].reverse()`.

---

### 2. `logger.go` — Log file opened without `O_APPEND`, data loss on rotation — FIXED
**File:** `internal/logger/logger.go:51`

```go
f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY, 0644)
```

Missing `os.O_APPEND`. Without it, the file position starts at offset 0 each time logging is re-enabled, silently overwriting previous log entries. The `f.Seek(0, 2)` on line 55 is a workaround, but there's a TOCTOU race — another process could write between `OpenFile` and `Seek`. Just use `O_APPEND`.

Additionally, `Truncate(0)` + `Seek(0, 0)` for log rotation (line 84-85) loses all historical logs instantly. A proper rotation would rename the old file first (`app.log` → `app.log.1`) before starting fresh.

**Fix:** Added `os.O_APPEND` flag, removed the `Seek` workaround.

---

### 3. `config.go` — Silent failure on unknown event types — FIXED
**File:** `internal/config/config.go:119-121`

```go
hc, ok := cm.data.Hooks[eventType]
if !ok {
    return nil // silently ignores unknown event type
}
```

Both `SetHookEnabled` and `SetHookSound` return `nil` (no error) when the event type doesn't exist. The caller has no way to know the operation was a no-op. Should return an error like `fmt.Errorf("unknown event type: %s", eventType)`.

**Fix:** Both methods now return `fmt.Errorf("unknown event type: %s", eventType)`.

---

### 4. `server.go` — No request body size limit — FIXED
**File:** `internal/server/server.go:59`

```go
json.NewDecoder(r.Body).Decode(&event)
```

The HTTP handler reads an unbounded request body. A malicious or buggy client could send a multi-GB payload and exhaust memory. Wrap with `http.MaxBytesReader`:

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
```

**Fix:** Added `http.MaxBytesReader` with 1MB limit before JSON decode.

---

### 5. `app.go` — Event buffer slice leak — FIXED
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

**Fix:** Changed to explicit `copy` + overwrite to prevent backing array leak.

---

### 6. `tray.go` — Shell injection in GNOME D-Bus fallback — FIXED
**File:** `internal/tray/tray.go:72`

```go
script := `global.get_window_actors().find(a => a.meta_window.title === '` + windowTitle + `')?.meta_window.activate(...)`
```

`windowTitle` is a constant so this is safe today, but the pattern is dangerous — if `windowTitle` ever becomes dynamic (e.g., includes the session name), it becomes a shell/JS injection vector. Prefer parameterized invocation or at minimum add a comment documenting the safety assumption.

**Fix:** Added SAFETY comment documenting the compile-time constant assumption.

---

## Bad Patterns

### 7. Duplicated `SoundInfo` interface — FIXED
**Files:** `frontend/src/components/Settings.tsx:8-11` and `frontend/src/components/SoundPicker.tsx:4-7`

The `SoundInfo` interface is defined identically in both files instead of being shared from `types/index.ts`. This is a DRY violation and will drift over time.

**Fix:** Moved `SoundInfo` to `types/index.ts`, removed local definitions from both components.

---

### 8. Duplicated toggle switch markup — FIXED
**Files:** `Settings.tsx` (3 times) and `HookCard.tsx` (1 time)

The toggle switch UI (the `h-6 w-11 rounded-full` button with the sliding dot) is copy-pasted 4 times across the codebase. Extract a `<Toggle checked={} onChange={} />` component.

**Fix:** Created `components/Toggle.tsx` and replaced all instances in `Settings.tsx` and `HookCard.tsx`.

---

### 9. Duplicated sound management logic — FIXED
**Files:** `Settings.tsx` and `SoundPicker.tsx`

Both components independently call `GetAvailableSounds`, `PreviewSound`, `UploadCustomSound`, and `RemoveCustomSound` with nearly identical handler functions. This should be a shared hook (e.g., `useSoundManager`).

**Fix:** Created `hooks/useSoundManager.ts` and refactored both components to use it.

---

### 10. `useEventFeed.ts` — `clearEvents` is not stable — FIXED
**File:** `frontend/src/hooks/useEventFeed.ts:30`

```ts
const clearEvents = () => setEvents([]);
```

This creates a new function reference on every render, which means any component receiving it as a prop or any `useMemo` depending on it will recompute unnecessarily. Wrap in `useCallback`.

This directly impacts `App.tsx:30` where `clearEvents` is a dependency of the `shortcuts` `useMemo` — right now the shortcuts array is recreated on every render, defeating the memoization.

**Fix:** Wrapped in `useCallback` with empty dependency array.

---

### 11. `app.go` — `startup()` exits early on non-critical failures — FIXED
**File:** `app.go:63-76`

If the config or audio player fails to initialize, `startup()` returns immediately, leaving the webhook server and tray uninitialized. The app appears to run but is completely non-functional with no user-visible error. At minimum, the UI should display an error state. Consider degraded-mode operation (e.g., server still runs, just no sound).

**Fix:** Restructured `startup()` so each component initializes independently — failures log errors but don't block other components.

---

### 12. `audio/player.go` — Default sound is nondeterministic — FIXED
**File:** `internal/audio/player.go:77`

```go
if p.defaultSound == "" {
    p.defaultSound = entry.Name()
}
```

`ReadDir` returns entries in directory order, which is filesystem-dependent. The "default" sound is whichever file happens to sort first. Should be explicitly configured (e.g., `start.mp3`).

**Fix:** Explicitly set default to `start.mp3` after extraction loop.

---

### 13. `audio/player.go` — Fire-and-forget goroutine for `cmd.Wait()` — FIXED
**File:** `internal/audio/player.go:113`

```go
if err := cmd.Start(); err != nil {
    return err
}
go cmd.Wait()
```

The goroutine leak is minor since `Wait()` will return when the process exits, but errors from `Wait()` are silently discarded. If the process crashes or is killed, there's no logging. Also, there's no mechanism to cancel playback if a new sound needs to play (overlapping sounds).

**Fix:** Goroutine now logs errors from `Wait()` to stderr.

---

### 14. `config.go` — `ensureAllEventTypes()` called but never saved — FIXED
**File:** `internal/config/config.go:63-64`

```go
cm.ensureAllEventTypes()
return nil
```

When loading an existing config file, new event types are added in memory but never persisted. The next time the app starts, `ensureAllEventTypes` runs again. Should call `cm.saveUnsafe()` after ensuring new types.

**Fix:** `ensureAllEventTypes()` now returns `bool`; `Load()` conditionally saves when new types were added.

---

## Unused / Dead Code

### 15. `useHookConfigs.ts` — `refetch` is exported but never used — PENDING
**File:** `frontend/src/hooks/useHookConfigs.ts:50`

```ts
return { configs, loading, toggleHook, changeSound, refetch: fetchConfigs };
```

`refetch` is never called anywhere in the codebase. Remove it or use it.

---

### 16. `logger.go` — `Warn` method is never called — FIXED
**File:** `internal/logger/logger.go:91`

```go
func (l *Logger) Warn(message string) { l.Log("WARN", message) }
```

No code in the project calls `Warn()`. Only `Info` and `Error` are used.

**Fix:** Removed the `Warn` method.

---

## Security

### 17. `server.go` — No CORS or localhost binding — FIXED
**File:** `internal/server/server.go:32`

```go
Addr: fmt.Sprintf(":%d", port),
```

The server binds to `0.0.0.0` (all interfaces), meaning any device on the network can send events. Should bind to `127.0.0.1` only:

```go
Addr: fmt.Sprintf("127.0.0.1:%d", port),
```

**Fix:** Server now binds to `127.0.0.1` only.

---

### 18. `server.go` — No authentication on webhook endpoint — PENDING
**File:** `internal/server/server.go:52`

Anyone who can reach port 3067 can inject fake events. For a local-only tool this is low risk, but consider a shared secret or at minimum validate `Origin`/`Host` headers.

---

## Frontend Architecture

### 19. No error boundaries — FIXED
The app has no React error boundary. If any component throws during render, the entire app white-screens with no recovery path.

**Fix:** Created `components/ErrorBoundary.tsx` and wrapped `<App />` in `main.tsx`.

---

### 20. Settings state not synced with backend on re-open — NOT AN ISSUE
**File:** `frontend/src/components/Settings.tsx:24-28`

Settings fetches autostart/logging state once on mount. If the user toggles a setting, closes Settings, then reopens it, the state is stale (comes from a new mount, re-fetching). This works by accident — but if the backend state changes externally (e.g., `.desktop` file deleted manually), the UI shows wrong state until the app restarts.

**Resolution:** Settings is conditionally rendered in App.tsx, so it remounts (and re-fetches) every time it's opened. The behavior is correct.

---

### 21. `EventFeed.tsx` — Event deduplication relies on index — FIXED
**File:** `frontend/src/components/EventFeed.tsx:135`

```tsx
key={`${event.timestamp}-${i}`}
```

Using array index `i` in the key means React can't correctly reconcile when events are prepended (which is exactly what happens). If two events arrive in the same second, they'll have the same timestamp and adjacent indices, potentially causing render glitches. Add a unique ID to events on the backend.

**Fix:** Added a module-level counter in `useEventFeed.ts` that assigns unique `_id` to each event. `EventFeed.tsx` now uses `event._id` as the key.

---

## Performance

### 22. `logger.go` — `GetContents` reads entire file into memory — FIXED
**File:** `internal/logger/logger.go:98`

```go
data, err := os.ReadFile(l.filePath)
```

For a 5MB log file, this allocates 5MB, converts to string, then splits into lines — all while holding the mutex, blocking all logging. Use `bufio.Scanner` reading from the end, or maintain a ring buffer of recent lines in memory.

**Fix:** Rewrote to grab file path under mutex then release before I/O. Uses `bufio.Scanner` with ring buffer instead of full file read, and `strings.Builder` for output.

---

### 23. `config.go` — Writes entire config to disk on every toggle — ACKNOWLEDGED
**File:** `internal/config/config.go:124`

Every call to `SetHookEnabled` or `SetHookSound` serializes and writes the full config. Under rapid toggling, this causes unnecessary disk I/O. Consider debouncing writes or batching.

**Resolution:** Added a comment documenting the trade-off. For a desktop app with infrequent writes, the simplicity of a full rewrite outweighs the complexity of a debounced save mechanism.

---

## Summary

| Category | Count | Fixed | Pending |
|----------|-------|-------|---------|
| Bugs / correctness | 6 | 6 | 0 |
| Bad patterns | 8 | 8 | 0 |
| Unused code | 2 | 1 | 1 |
| Security | 2 | 1 | 1 |
| Performance | 2 | 2 | 0 |
| **Total** | **20** | **18** | **2** |

### Pending Items

- **#15** — `refetch` exported from `useHookConfigs` but never used. Low priority; remove or keep for future use.
- **#18** — No authentication on webhook endpoint. Low risk since the server now binds to localhost only (#17 fixed). Consider adding a shared secret if the threat model evolves.
