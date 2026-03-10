package audio

import (
	"embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"claude-hooks-listener/internal/models"
)

var supportedExtensions = map[string]bool{
	".mp3":  true,
	".wav":  true,
	".ogg":  true,
	".flac": true,
}

type Player struct {
	cacheDir      string
	soundFiles    embed.FS
	defaultSound  string
	bundledSounds map[string]bool
}

func NewPlayer(soundFiles embed.FS) (*Player, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	cacheDir := filepath.Join(homeDir, ".cache", "claude-hooks-listener", "sounds")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, err
	}

	p := &Player{
		cacheDir:      cacheDir,
		soundFiles:    soundFiles,
		bundledSounds: make(map[string]bool),
	}

	if err := p.extractSounds(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Player) extractSounds() error {
	entries, err := p.soundFiles.ReadDir("sounds")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		data, err := p.soundFiles.ReadFile("sounds/" + entry.Name())
		if err != nil {
			continue
		}

		destPath := filepath.Join(p.cacheDir, entry.Name())
		if err := os.WriteFile(destPath, data, 0644); err != nil {
			continue
		}

		p.bundledSounds[entry.Name()] = true
	}

	// Explicitly use start.mp3 as the default sound
	defaultPath := filepath.Join(p.cacheDir, "start.mp3")
	if _, err := os.Stat(defaultPath); err == nil {
		p.defaultSound = defaultPath
	}

	return nil
}

func (p *Player) Play(soundFile string) error {
	filePath := p.resolveSoundPath(soundFile)
	if filePath == "" {
		return fmt.Errorf("no sound file available")
	}

	// Determine player command based on file extension
	var cmd *exec.Cmd
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".wav":
		cmd = exec.Command("paplay", filePath)
	case ".mp3", ".ogg", ".flac":
		// Try ffplay (from ffmpeg) for mp3/ogg/flac, fall back to paplay
		if path, err := exec.LookPath("ffplay"); err == nil && path != "" {
			cmd = exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", filePath)
		} else if path, err := exec.LookPath("mpv"); err == nil && path != "" {
			cmd = exec.Command("mpv", "--no-video", "--really-quiet", filePath)
		} else {
			cmd = exec.Command("paplay", filePath)
		}
	default:
		cmd = exec.Command("paplay", filePath)
	}

	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			fmt.Fprintf(os.Stderr, "audio playback error: %v\n", err)
		}
	}()
	return nil
}

func (p *Player) resolveSoundPath(soundFile string) string {
	if soundFile != "" {
		// Check if it's an absolute path
		if filepath.IsAbs(soundFile) {
			if _, err := os.Stat(soundFile); err == nil {
				return soundFile
			}
		}
		// Check in cache dir
		cached := filepath.Join(p.cacheDir, soundFile)
		if _, err := os.Stat(cached); err == nil {
			return cached
		}
	}
	return p.defaultSound
}

func (p *Player) GetAvailableSounds() []models.SoundInfo {
	var sounds []models.SoundInfo
	entries, err := os.ReadDir(p.cacheDir)
	if err != nil {
		return sounds
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			sounds = append(sounds, models.SoundInfo{
				Name:    entry.Name(),
				Bundled: p.bundledSounds[entry.Name()],
			})
		}
	}
	return sounds
}

func (p *Player) AddCustomSound(srcPath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(srcPath))
	if !supportedExtensions[ext] {
		return "", fmt.Errorf("unsupported audio format: %s (supported: .mp3, .wav, .ogg, .flac)", ext)
	}

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return "", fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	baseName := filepath.Base(srcPath)
	destName := baseName
	nameWithoutExt := strings.TrimSuffix(baseName, ext)

	// Avoid overwriting existing files by adding numeric suffix
	for i := 1; ; i++ {
		destPath := filepath.Join(p.cacheDir, destName)
		if _, err := os.Stat(destPath); os.IsNotExist(err) {
			break
		}
		destName = fmt.Sprintf("%s_%d%s", nameWithoutExt, i, ext)
	}

	destPath := filepath.Join(p.cacheDir, destName)
	destFile, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		os.Remove(destPath)
		return "", fmt.Errorf("failed to copy sound file: %w", err)
	}

	return destName, nil
}

func (p *Player) RemoveCustomSound(filename string) error {
	if p.bundledSounds[filename] {
		return fmt.Errorf("cannot delete bundled sound: %s", filename)
	}

	// Sanitize filename to prevent path traversal
	if filepath.Base(filename) != filename {
		return fmt.Errorf("invalid filename")
	}

	destPath := filepath.Join(p.cacheDir, filename)
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		return fmt.Errorf("sound file not found: %s", filename)
	}

	return os.Remove(destPath)
}
