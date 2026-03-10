# Tasks Tracker

## Phase 1: Project Scaffolding
- [ ] Initialize Wails project with react-ts template
- [ ] Add TailwindCSS to frontend
- [ ] Configure wails.json (title, dimensions)
- [ ] Add default sound files with Go embed
- [ ] Clean up boilerplate

## Phase 2: Backend
- [ ] Define data models (internal/models/event.go)
- [ ] Create config manager (internal/config/config.go)
- [ ] Create sound player (internal/audio/player.go)
- [ ] Create HTTP webhook server (internal/server/server.go)
- [ ] Wire App struct with bound methods
- [ ] Add real-time event push to frontend

## Phase 3: Frontend
- [ ] Create TypeScript types
- [ ] Create HookCard component
- [ ] Create HookList component
- [ ] Create EventFeed component
- [ ] Create SoundPicker component
- [ ] Create Header component
- [ ] Create custom hooks (useHookConfigs, useEventFeed)
- [ ] Wire up App.tsx layout

## Phase 4: System Integration
- [ ] Add system tray support (fyne.io/systray)
- [ ] Implement hide-on-close (background mode)
- [ ] Implement autostart via .desktop file
- [ ] Add --background CLI flag
- [ ] Create Settings UI component

## Phase 5: Polish
- [ ] Create logging system (internal/logger/logger.go)
- [ ] Add error handling across subsystems
- [ ] UI polish (icons, colors, status footer)
- [ ] Add logging UI to Settings
- [ ] Build and package verification
