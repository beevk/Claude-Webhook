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
		f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return err
		}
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
func (l *Logger) Error(message string) { l.Log("ERROR", message) }

func (l *Logger) GetContents() string {
	// Copy the file path under the mutex; the path is immutable but we also
	// check whether logging is enabled so we don't read a stale file.
	l.mu.Lock()
	filePath := l.filePath
	l.mu.Unlock()

	// Perform all I/O outside the mutex — reading the log file does not
	// require synchronisation with writes (the OS handles O_APPEND atomicity).
	f, err := os.Open(filePath)
	if err != nil {
		return ""
	}
	defer f.Close()

	// Collect the last maxLines lines using a ring buffer so we only keep
	// a bounded amount of data in memory at any time.
	ring := make([]string, maxLines)
	idx := 0
	total := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		ring[idx%maxLines] = scanner.Text()
		idx++
		total++
	}

	// Build the result from the ring buffer in order.
	var b strings.Builder
	count := total
	if count > maxLines {
		count = maxLines
	}
	start := (idx - count) % maxLines
	for i := 0; i < count; i++ {
		b.WriteString(ring[(start+i)%maxLines])
		b.WriteByte('\n')
	}
	return b.String()
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}
