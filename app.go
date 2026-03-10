package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"claude-hooks-listener/internal/audio"
	"claude-hooks-listener/internal/autostart"
	"claude-hooks-listener/internal/config"
	"claude-hooks-listener/internal/logger"
	"claude-hooks-listener/internal/models"
	"claude-hooks-listener/internal/server"
	"claude-hooks-listener/internal/tray"
)

const (
	maxRecentEvents    = 100
	defaultWebhookPort = 3067
)

//go:embed public/appicon.png
var appIcon []byte

type App struct {
	ctx         context.Context
	config      *config.ConfigManager
	server      *server.WebhookServer
	player      *audio.Player
	logger      *logger.Logger
	tray        *tray.TrayManager
	events      []models.HookEvent
	mu          sync.RWMutex
	runningPort int

	soundFiles embed.FS
}

func NewApp(soundFiles embed.FS) *App {
	return &App{
		events:     make([]models.HookEvent, 0, maxRecentEvents),
		soundFiles: soundFiles,
	}
}

// installDesktopIntegration ensures the .desktop file and icon are present
// in ~/.local/share so that GNOME/Wayland can display the correct taskbar icon.
func installDesktopIntegration() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}

	// Install icon
	iconDir := filepath.Join(home, ".local", "share", "icons", "hicolor", "256x256", "apps")
	iconPath := filepath.Join(iconDir, "claude-hooks-listener.png")
	if _, err := os.Stat(iconPath); os.IsNotExist(err) {
		os.MkdirAll(iconDir, 0755)
		os.WriteFile(iconPath, appIcon, 0644)
	}

	// Install .desktop file
	appsDir := filepath.Join(home, ".local", "share", "applications")
	desktopPath := filepath.Join(appsDir, "claude-hooks-listener.desktop")
	if _, err := os.Stat(desktopPath); os.IsNotExist(err) {
		os.MkdirAll(appsDir, 0755)
		desktopContent := `[Desktop Entry]
Name=Claude Hook Listener
Comment=Listen for Claude Code hook events and play notification sounds
Exec=claude-hooks-listener
Icon=claude-hooks-listener
Type=Application
Categories=Utility;Development;
StartupNotify=true
StartupWMClass=claude-hooks-listener
`
		os.WriteFile(desktopPath, []byte(desktopContent), 0644)
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Install .desktop file and icon for Wayland taskbar icon support
	installDesktopIntegration()

	// Initialize logger
	log, err := logger.NewLogger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
	} else {
		a.logger = log
	}

	// Initialize config (degraded without it)
	cfg, err := config.NewConfigManager()
	if err != nil {
		fmt.Printf("Failed to initialize config: %v\n", err)
		a.logError("Failed to initialize config: " + err.Error())
	} else {
		a.config = cfg
	}

	// Initialize audio player (degraded without it)
	player, err := audio.NewPlayer(a.soundFiles)
	if err != nil {
		fmt.Printf("Failed to initialize audio player: %v\n", err)
		a.logError("Failed to initialize audio player: " + err.Error())
	} else {
		a.player = player
	}

	// Initialize and start webhook server
	port := defaultWebhookPort
	if a.config != nil {
		port = a.config.GetWebhookPort()
	}
	a.server = server.NewWebhookServer(port, a.onEventReceived)
	if err := a.server.Start(); err != nil {
		fmt.Printf("Failed to start webhook server: %v\n", err)
		a.logError("Failed to start webhook server: " + err.Error())
	} else {
		a.runningPort = port
		a.logInfo(fmt.Sprintf("Webhook server listening on port %d", port))
	}

	// Initialize system tray
	a.tray = tray.NewTrayManager(ctx, appIcon, func() {
		runtime.Quit(ctx)
	})
	a.tray.Start()
}

func (a *App) shutdown(ctx context.Context) {
	if a.server != nil {
		a.server.Stop(ctx)
	}
	if a.logger != nil {
		a.logger.Close()
	}
}

func (a *App) logInfo(msg string) {
	if a.logger != nil {
		a.logger.Info(msg)
	}
}

func (a *App) logError(msg string) {
	if a.logger != nil {
		a.logger.Error(msg)
	}
}

func (a *App) onEventReceived(event models.HookEvent) {
	// Always use system time for event timestamps
	event.Timestamp = time.Now().Unix()

	// Store event
	a.mu.Lock()
	if len(a.events) >= maxRecentEvents {
		copy(a.events, a.events[1:])
		a.events[len(a.events)-1] = event
	} else {
		a.events = append(a.events, event)
	}
	a.mu.Unlock()

	a.logInfo(fmt.Sprintf("Event received: %s from %s", event.EventType, event.AgentID))

	// Check config and play sound if enabled
	if a.config != nil {
		hc, ok := a.config.GetHookConfig(event.EventType)
		if ok && hc.Enabled && a.player != nil {
			if err := a.player.Play(hc.SoundFile); err != nil {
				a.logError(fmt.Sprintf("Failed to play sound for %s: %v", event.EventType, err))
			}
		}
	}

	// Emit event to frontend
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "hook-event", event)
	}
}

// GetAllHookConfigs returns all hook configurations for the UI
func (a *App) GetAllHookConfigs() []models.HookConfig {
	if a.config == nil {
		return nil
	}
	return a.config.GetAllHookConfigs()
}

// SetHookEnabled toggles a hook on/off
func (a *App) SetHookEnabled(eventType string, enabled bool) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	return a.config.SetHookEnabled(eventType, enabled)
}

// SetHookSound sets a custom sound for a hook
func (a *App) SetHookSound(eventType string, soundFile string) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	return a.config.SetHookSound(eventType, soundFile)
}

// GetRecentEvents returns recent events for display
func (a *App) GetRecentEvents() []models.HookEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make([]models.HookEvent, len(a.events))
	copy(result, a.events)
	return result
}

// GetAvailableSounds lists available sound files with metadata
func (a *App) GetAvailableSounds() []models.SoundInfo {
	if a.player == nil {
		return nil
	}
	return a.player.GetAvailableSounds()
}

// UploadCustomSound opens a file dialog for the user to select a sound file
func (a *App) UploadCustomSound() (string, error) {
	if a.player == nil {
		return "", fmt.Errorf("player not initialized")
	}

	selection, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Sound File",
		Filters: []runtime.FileFilter{
			{DisplayName: "Audio Files", Pattern: "*.mp3;*.wav;*.ogg;*.flac"},
		},
	})
	if err != nil {
		return "", err
	}
	if selection == "" {
		return "", nil // User cancelled
	}

	return a.player.AddCustomSound(selection)
}

// RemoveCustomSound deletes a user-uploaded custom sound
func (a *App) RemoveCustomSound(filename string) error {
	if a.player == nil {
		return fmt.Errorf("player not initialized")
	}
	return a.player.RemoveCustomSound(filename)
}

// PreviewSound plays a sound for preview
func (a *App) PreviewSound(soundFile string) error {
	if a.player == nil {
		return fmt.Errorf("player not initialized")
	}
	return a.player.Play(soundFile)
}

// GetServerStatus returns the webhook server status
func (a *App) GetServerStatus() map[string]interface{} {
	return map[string]interface{}{
		"port":      a.runningPort,
		"running":   a.server != nil,
		"timestamp": time.Now().Unix(),
	}
}

// GetWebhookPort returns the configured webhook port
func (a *App) GetWebhookPort() int {
	if a.config == nil {
		return defaultWebhookPort
	}
	return a.config.GetWebhookPort()
}

// SetWebhookPort persists the desired port to config (does NOT restart the server)
func (a *App) SetWebhookPort(port int) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	return a.config.SetWebhookPort(port)
}

// RestartServer stops the current server and starts a new one on the configured port
func (a *App) RestartServer() error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	newPort := a.config.GetWebhookPort()

	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if a.server != nil {
		if err := a.server.Stop(stopCtx); err != nil {
			a.logError(fmt.Sprintf("Server stop error during restart: %v", err))
		}
	}

	a.server = server.NewWebhookServer(newPort, a.onEventReceived)
	if err := a.server.Start(); err != nil {
		a.server = nil
		a.runningPort = 0
		return fmt.Errorf("failed to start server on port %d: %w", newPort, err)
	}

	a.runningPort = newPort
	a.logInfo(fmt.Sprintf("Server restarted on port %d", newPort))

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "server-restarted", newPort)
	}
	return nil
}

// GetAutostartEnabled checks if autostart is enabled
func (a *App) GetAutostartEnabled() bool {
	return autostart.IsEnabled()
}

// SetAutostartEnabled enables or disables autostart
func (a *App) SetAutostartEnabled(enabled bool) error {
	if enabled {
		execPath, err := os.Executable()
		if err != nil {
			return err
		}
		return autostart.Enable(execPath)
	}
	return autostart.Disable()
}

// GetLoggingEnabled checks if logging is enabled
func (a *App) GetLoggingEnabled() bool {
	if a.logger == nil {
		return false
	}
	return a.logger.IsEnabled()
}

// SetLoggingEnabled enables or disables logging
func (a *App) SetLoggingEnabled(enabled bool) error {
	if a.logger == nil {
		return fmt.Errorf("logger not initialized")
	}
	return a.logger.SetEnabled(enabled)
}

// GetLogContents returns the last 100 lines of log
func (a *App) GetLogContents() string {
	if a.logger == nil {
		return ""
	}
	return a.logger.GetContents()
}
