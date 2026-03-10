# Claude Hook Listener

A Linux desktop app that listens for [Claude Code](https://docs.anthropic.com/en/docs/claude-code) hook events and plays notification sounds. Built with [Wails v2](https://wails.io/) (Go + React/TypeScript).

<!-- ![Screenshot](docs/screenshot.png) -->

## Features

- Real-time event feed showing Claude Code activity (tool use, thinking, errors, etc.)
- Configurable notification sounds per event type
- System tray integration
- Webhook server that receives events from Claude Code hooks

## System Prerequisites

### Build tools

- **Go** >= 1.23
- **Node.js** >= 18 + npm
- **Wails CLI v2**:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Linux system dependencies

Wails requires GTK and WebKit development libraries:

```bash
# Debian/Ubuntu
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev build-essential pkg-config

# Fedora
sudo dnf install gtk3-devel webkit2gtk4.1-devel gcc-c++ pkgconf-pkg-config

# Arch
sudo pacman -S gtk3 webkit2gtk-4.1 base-devel
```

**Audio** (for notification sounds):

```bash
# Debian/Ubuntu
sudo apt install libasound2-dev   # ALSA

# Fedora
sudo dnf install alsa-lib-devel

# Arch
sudo pacman -S alsa-lib
```

### For AppImage builds

- `wget` or `curl` (to download appimagetool)
- `file` command
- `fuse` or `libfuse2` (to run AppImages)

### Claude Code

- [Claude Code CLI](https://docs.anthropic.com/en/docs/claude-code) must be installed for hook integration

## Installation & Build

```bash
# Clone the repository
git clone https://github.com/bivek/claude-hooks-listener.git
cd claude-hooks-listener

# Install frontend dependencies
make install

# Build the production binary
make build

# Run the app
make run
```

## AppImage Build

Build a portable AppImage for easy distribution:

```bash
make appimage
```

This produces `build/linux/Claude_Hook_Listener-x86_64.AppImage`. Run it directly:

```bash
chmod +x build/linux/Claude_Hook_Listener-x86_64.AppImage
./build/linux/Claude_Hook_Listener-x86_64.AppImage
```

## Hook Setup

The app receives events from Claude Code via a hook script. Install it with:

```bash
make hooks
```

This copies `.claude/hooks/notify-app.sh` to `~/.claude/hooks/`. The script:

1. Reads hook event data from stdin (provided by Claude Code)
2. Maps Claude Code event names (e.g., `PreToolUse`, `Stop`) to app event types
3. POSTs the normalized payload to the app's webhook server at `http://localhost:3067/hooks/agent-event`

Then configure Claude Code to use the hook by adding it to your Claude Code hooks configuration. The script handles these events: `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `UserPromptSubmit`, `Stop`, `PermissionRequest`, `Notification`, `SessionStart`, `SessionEnd`, `SubagentStop`, and `PreCompact`.

## Configuration

- **Webhook port**: The app listens on port `3067` by default. This can be changed in the app's settings.
- **Sounds**: Each event type can have a custom notification sound. Configure sounds per event type in the settings panel.
- **Autostart**: The app can be set to start automatically on login via settings.

## Development

```bash
# Run in development mode with hot reload
make dev

# Type-check and lint frontend
make lint

# Clean build artifacts
make clean
```

### Project Structure

```
claude-hooks-listener/
├── app.go                  # Main Wails app (Go backend)
├── main.go                 # Entry point
├── frontend/               # React/TypeScript frontend
│   ├── src/
│   │   ├── App.tsx
│   │   ├── components/     # UI components (EventFeed, Settings, etc.)
│   │   ├── hooks/          # React hooks (useEventFeed, useSoundManager)
│   │   └── types/          # TypeScript type definitions
│   └── wailsjs/            # Auto-generated Wails bindings
├── internal/
│   ├── audio/              # Sound playback (ALSA)
│   ├── config/             # App configuration management
│   ├── logger/             # Logging
│   ├── server/             # Webhook HTTP server
│   └── tray/               # System tray integration
├── scripts/
│   └── build-appimage.sh   # AppImage packaging script
├── build/
│   ├── appicon.png
│   └── linux/
│       └── claude-hooks-listener.desktop
├── Makefile
└── wails.json
```

## License

MIT
