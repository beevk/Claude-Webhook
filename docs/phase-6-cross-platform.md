# Phase 6: Cross-Platform -- Windows, macOS, and Linux Support

## Goal

Make the app build and run correctly on Linux, macOS, and Windows with platform-appropriate paths, audio playback, autostart, and hook script generation.

## Steps

### 6.1 OS-Correct Paths

Create `internal/paths/paths.go` with platform-aware path resolution:

```go
func ConfigDir() string    // config file location
func DataDir() string      // logs, sounds, app data
func HookScriptPath() string
```

| Platform | Config Dir | Data Dir |
|----------|-----------|----------|
| Linux | `~/.config/claude-hooks-listener` | `~/.local/share/claude-hooks-listener` |
| macOS | `~/Library/Application Support/claude-hooks-listener` | `~/Library/Application Support/claude-hooks-listener` |
| Windows | `%APPDATA%\claude-hooks-listener` | `%APPDATA%\claude-hooks-listener` |

Use `os.UserConfigDir()` and `os.UserHomeDir()` as base, with platform-specific overrides where needed.

### 6.2 Audio Build Tags

Use Go build tags to select the audio backend per platform:

- `internal/audio/player_linux.go` -- `//go:build linux` -- uses `paplay` (PulseAudio) or `aplay` (ALSA fallback)
- `internal/audio/player_darwin.go` -- `//go:build darwin` -- uses `afplay`
- `internal/audio/player_windows.go` -- `//go:build windows` -- uses `powershell -c (New-Object Media.SoundPlayer ...).PlaySync()` or the `winmm` API via syscall

Each file implements the same `Play(soundPath string) error` function signature. The common interface lives in `internal/audio/player.go`.

```go
// player.go -- shared interface
type Player interface {
    Play(path string) error
}
```

```go
// player_linux.go
//go:build linux

func NewPlayer() Player { ... } // exec paplay
```

```go
// player_darwin.go
//go:build darwin

func NewPlayer() Player { ... } // exec afplay
```

```go
// player_windows.go
//go:build windows

func NewPlayer() Player { ... } // exec powershell or winmm
```

### 6.3 Autostart Build Tags

Similarly, platform-specific autostart:

- `internal/autostart/autostart_linux.go` -- `//go:build linux` -- writes `.desktop` file to `~/.config/autostart/`
- `internal/autostart/autostart_darwin.go` -- `//go:build darwin` -- creates a Launch Agent plist in `~/Library/LaunchAgents/`
- `internal/autostart/autostart_windows.go` -- `//go:build windows` -- creates a shortcut in `shell:startup` or adds a registry key under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

Each file implements `Enable(appPath string) error`, `Disable() error`, and `IsEnabled() bool`.

### 6.4 Windows Hook Script

The Claude hooks config calls a script to POST events. On Linux/macOS this is a bash script using `curl`. On Windows, generate a PowerShell script instead:

Create `internal/hooks/script_windows.go`:

```powershell
# claude-hook.ps1
param([string]$EventType, [string]$Payload)
$body = @{ event = $EventType; data = $Payload } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:3067/hook" -Method Post -Body $body -ContentType "application/json"
```

Create `internal/hooks/script_unix.go` (build tag `!windows`) for the existing bash/curl approach.

### 6.5 Linux Packaging

Support building a `.deb` package for Debian/Ubuntu:

- Add `build/linux/` directory with:
  - `control` -- Debian package metadata (name, version, description, dependencies like `libgtk-3-0`, `libwebkit2gtk-4.0`)
  - `postinst` -- post-install script to set up default config
- Use `dpkg-deb` to assemble the package
- Install location: `/usr/local/bin/claude-hooks-listener`
- Desktop entry: `/usr/share/applications/claude-hooks-listener.desktop`

### 6.6 Makefile Targets

Add cross-platform build targets to the Makefile:

```makefile
build-linux:
	GOOS=linux GOARCH=amd64 wails build -platform linux/amd64

build-darwin:
	GOOS=darwin GOARCH=amd64 wails build -platform darwin/amd64

build-darwin-arm:
	GOOS=darwin GOARCH=arm64 wails build -platform darwin/arm64

build-windows:
	GOOS=windows GOARCH=amd64 wails build -platform windows/amd64

build-all: build-linux build-darwin build-darwin-arm build-windows

package-deb: build-linux
	mkdir -p build/deb/usr/local/bin
	cp build/bin/claude-hooks-listener build/deb/usr/local/bin/
	cp -r build/linux/DEBIAN build/deb/DEBIAN
	dpkg-deb --build build/deb build/claude-hooks-listener.deb

clean:
	rm -rf build/bin build/deb
```

## Verification

1. `make build-linux` produces a working binary on Linux
2. `make build-darwin` produces a working binary on macOS (requires macOS or cross-compile toolchain)
3. `make build-windows` produces a `.exe` on Windows (requires Windows or cross-compile toolchain)
4. On each platform, config/data files are created in the correct OS-standard location
5. Audio plays using the platform-native command (`paplay`, `afplay`, PowerShell)
6. Autostart enable/disable works with the platform-appropriate mechanism
7. On Windows, the generated hook script is `.ps1` and uses `Invoke-RestMethod`
8. `make package-deb` produces a valid `.deb` file that installs cleanly

## Files Created/Modified

| File | Action |
|------|--------|
| `internal/paths/paths.go` | New -- cross-platform path resolution |
| `internal/audio/player.go` | Modified -- extract shared `Player` interface |
| `internal/audio/player_linux.go` | New -- Linux audio via `paplay`/`aplay` |
| `internal/audio/player_darwin.go` | New -- macOS audio via `afplay` |
| `internal/audio/player_windows.go` | New -- Windows audio via PowerShell/winmm |
| `internal/autostart/autostart_linux.go` | Renamed from `autostart.go`, add build tag |
| `internal/autostart/autostart_darwin.go` | New -- macOS Launch Agent autostart |
| `internal/autostart/autostart_windows.go` | New -- Windows registry/startup autostart |
| `internal/hooks/script_unix.go` | New -- bash/curl hook script generation |
| `internal/hooks/script_windows.go` | New -- PowerShell hook script generation |
| `build/linux/DEBIAN/control` | New -- Debian package metadata |
| `build/linux/DEBIAN/postinst` | New -- post-install script |
| `Makefile` | Modified -- add cross-platform and packaging targets |
