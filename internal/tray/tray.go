package tray

import (
	"context"
	"os/exec"
	"time"

	"fyne.io/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const windowTitle = "Claude Hook Listener"

type TrayManager struct {
	ctx     context.Context
	icon    []byte
	onQuit  func()
}

func NewTrayManager(ctx context.Context, icon []byte, onQuit func()) *TrayManager {
	return &TrayManager{
		ctx:    ctx,
		icon:   icon,
		onQuit: onQuit,
	}
}

func (t *TrayManager) Start() {
	go systray.Run(t.onReady, t.onExit)
}

func (t *TrayManager) onReady() {
	systray.SetIcon(t.icon)
	systray.SetTitle(windowTitle)
	systray.SetTooltip(windowTitle + " - Listening for events")

	mShow := systray.AddMenuItem("Show Window", "Show the application window")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")

	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				runtime.WindowUnminimise(t.ctx)
				runtime.WindowShow(t.ctx)
				// Small delay to let the window appear before activating
				time.Sleep(100 * time.Millisecond)
				activateWindow()
			case <-mQuit.ClickedCh:
				systray.Quit()
				if t.onQuit != nil {
					t.onQuit()
				}
				return
			}
		}
	}()
}

// activateWindow brings the window to the foreground using platform tools.
// Tries xdotool first (works for XWayland windows on Wayland), then falls
// back to GNOME Shell D-Bus activation for native Wayland windows.
func activateWindow() {
	// Try xdotool first (works on X11 and XWayland)
	cmd := exec.Command("xdotool", "search", "--name", windowTitle, "windowactivate")
	if err := cmd.Run(); err == nil {
		return
	}

	// Fallback: use GNOME Shell D-Bus to activate the window
	// SAFETY: windowTitle is a compile-time constant. If it ever becomes dynamic,
	// this string concatenation must be replaced with parameterized invocation.
	script := `global.get_window_actors().find(a => a.meta_window.title === '` + windowTitle + `')?.meta_window.activate(global.get_current_time())`
	cmd = exec.Command("gdbus", "call", "--session",
		"--dest", "org.gnome.Shell",
		"--object-path", "/org/gnome/Shell",
		"--method", "org.gnome.Shell.Eval",
		script)
	_ = cmd.Run()
}

func (t *TrayManager) onExit() {
	// Cleanup
}
