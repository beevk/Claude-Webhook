package logger

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	maxLogSize = 5 * 1024 * 1024 // 5MB
	maxLines   = 100
)

type Logger struct {
	enabled  bool
	filePath string
	file     *os.File
	mu       sync.Mutex
}

func NewLogger() (*Logger, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	logDir := filepath.Join(homeDir, ".local", "share", "claude-hooks-listener")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	logPath := filepath.Join(logDir, "app.log")

	return &Logger{
		filePath: logPath,
		enabled:  false,
	}, nil
}

func (l *Logger) SetEnabled(enabled bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.enabled = enabled

	if enabled && l.file == nil {
		f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		f.Seek(0, 2) // seek to end
		l.file = f
	} else if !enabled && l.file != nil {
		l.file.Close()
		l.file = nil
	}

	return nil
}

func (l *Logger) IsEnabled() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.enabled
}

func (l *Logger) Log(level, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.enabled || l.file == nil {
		return
	}

	line := fmt.Sprintf("[%s] %s: %s\n", time.Now().Format(time.RFC3339), level, message)
	l.file.WriteString(line)

	// Check file size for rotation
	if info, err := l.file.Stat(); err == nil && info.Size() > maxLogSize {
		l.file.Truncate(0)
		l.file.Seek(0, 0)
		l.file.WriteString(fmt.Sprintf("[%s] INFO: Log file truncated (exceeded 5MB)\n", time.Now().Format(time.RFC3339)))
	}
}

func (l *Logger) Info(message string)  { l.Log("INFO", message) }
func (l *Logger) Warn(message string)  { l.Log("WARN", message) }
func (l *Logger) Error(message string) { l.Log("ERROR", message) }

func (l *Logger) GetContents() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := os.ReadFile(l.filePath)
	if err != nil {
		return ""
	}

	// Return last N lines
	lines := []string{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	start := 0
	if len(lines) > maxLines {
		start = len(lines) - maxLines
	}

	result := ""
	for i := start; i < len(lines); i++ {
		result += lines[i] + "\n"
	}
	return result
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}
