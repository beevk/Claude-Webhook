# Phase 4: System Integration -- System Tray, Autostart, Background Mode

## Goal

The app minimizes to system tray, can run in the background (HTTP server stays active), and optionally starts on login.

## Steps

### 4.1 System Tray

Add dependency:
```bash
go get fyne.io/systray
```

Create `internal/tray/tray.go`:

- Shows a tray icon (embed `build/appicon.png` via `//go:embed`)
- Menu items: "Show Window", "Quit"
- "Show Window" calls `runtime.WindowShow(ctx)`
- "Quit" calls `runtime.Quit(ctx)`

Integration in `app.go`:
- Start systray in `OnStartup` (in a goroutine, as `systray.Run` blocks)
- Wire menu click callbacks to Wails runtime window functions

### 4.2 Hide on Close (Background Mode)

In `main.go`, configure Wails to hide instead of quit on window close:

Option A -- simple:
```go
HideWindowOnClose: true,
```

Option B -- with more control via `OnBeforeClose`:
```go
OnBeforeClose: func(ctx context.Context) (prevent bool) {
    runtime.WindowHide(ctx)
    return true // prevent actual close
},
```

The HTTP server on port 3067 continues running when the window is hidden. Sounds still play.

### 4.3 Autostart

Create `internal/autostart/autostart.go`:

On Ubuntu/Linux, autostart uses `.desktop` files in `~/.config/autostart/`:

```go
func Enable(appPath string) error {
    content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Claude Hook Listener
Exec=%s --background
Hidden=false
X-GNOME-Autostart-enabled=true
`, appPath)
    return os.WriteFile(
        filepath.Join(os.Getenv("HOME"), ".config/autostart/claude-hooks-listener.desktop"),
        []byte(content), 0644,
    )
}

func Disable() error {
    return os.Remove(
        filepath.Join(os.Getenv("HOME"), ".config/autostart/claude-hooks-listener.desktop"),
    )
}

func IsEnabled() bool {
    _, err := os.Stat(
        filepath.Join(os.Getenv("HOME"), ".config/autostart/claude-hooks-listener.desktop"),
    )
    return err == nil
}
```

Add bound methods to App:
- `GetAutostartEnabled() bool`
- `SetAutostartEnabled(enabled bool) error`

### 4.4 Background Start Flag

Add `--background` CLI flag in `main.go`. When set:
- Start with `StartHidden: true` in Wails options
- Window does not show on startup
- HTTP server and system tray run normally

### 4.5 Frontend Settings Section

Add `frontend/src/components/Settings.tsx`:
- Toggle: "Start on login" -- calls `SetAutostartEnabled`
- Toggle: "Minimize to tray on close" (informational, always-on behavior)

## Verification

1. Close the window -- app stays in tray, icon visible
2. Click tray "Show Window" -- window reappears
3. Send curl while window is hidden -- sound still plays
4. Enable autostart, check `~/.config/autostart/claude-hooks-listener.desktop` exists
5. Run with `--background` flag, confirm window stays hidden but tray icon appears

## Files Created/Modified

| File | Action |
|------|--------|
| `internal/tray/tray.go` | New -- system tray management |
| `internal/autostart/autostart.go` | New -- autostart .desktop file management |
| `app.go` | Add autostart bound methods, tray startup |
| `main.go` | Add `--background` flag, `HideWindowOnClose`, `StartHidden` |
| `go.mod` | Add `fyne.io/systray` dependency |
| `frontend/src/components/Settings.tsx` | New -- settings UI |
