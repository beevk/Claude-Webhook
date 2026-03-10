package autostart

import (
	"fmt"
	"os"
	"path/filepath"
)

const desktopFileName = "claude-hooks-listener.desktop"

func desktopFilePath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".config", "autostart", desktopFileName)
}

func Enable(appPath string) error {
	dir := filepath.Dir(desktopFilePath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Claude Hook Listener
Exec=%s --background
Hidden=false
X-GNOME-Autostart-enabled=true
`, appPath)

	return os.WriteFile(desktopFilePath(), []byte(content), 0644)
}

func Disable() error {
	err := os.Remove(desktopFilePath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func IsEnabled() bool {
	_, err := os.Stat(desktopFilePath())
	return err == nil
}
