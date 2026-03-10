package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"claude-hooks-listener/internal/models"
)

type ConfigData struct {
	Hooks map[string]models.HookConfig `json:"hooks"`
}

type ConfigManager struct {
	mu       sync.RWMutex
	data     ConfigData
	filePath string
}

func NewConfigManager() (*ConfigManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".config", "claude-hooks-listener")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	cm := &ConfigManager{
		filePath: filepath.Join(configDir, "config.json"),
	}

	if err := cm.Load(); err != nil {
		return nil, err
	}

	return cm, nil
}

func (cm *ConfigManager) Load() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	data, err := os.ReadFile(cm.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			cm.initDefaults()
			return cm.saveUnsafe()
		}
		return err
	}

	if err := json.Unmarshal(data, &cm.data); err != nil {
		cm.initDefaults()
		return cm.saveUnsafe()
	}

	// Ensure all event types exist
	cm.ensureAllEventTypes()
	return nil
}

func (cm *ConfigManager) initDefaults() {
	cm.data.Hooks = make(map[string]models.HookConfig)
	for _, hc := range models.DefaultHookConfigs {
		cm.data.Hooks[hc.EventType] = hc
	}
}

func (cm *ConfigManager) ensureAllEventTypes() {
	for _, hc := range models.DefaultHookConfigs {
		if _, exists := cm.data.Hooks[hc.EventType]; !exists {
			cm.data.Hooks[hc.EventType] = hc
		}
	}
}

func (cm *ConfigManager) saveUnsafe() error {
	data, err := json.MarshalIndent(cm.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cm.filePath, data, 0644)
}

func (cm *ConfigManager) Save() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	return cm.saveUnsafe()
}

func (cm *ConfigManager) GetAllHookConfigs() []models.HookConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	configs := make([]models.HookConfig, 0, len(cm.data.Hooks))
	for _, hc := range cm.data.Hooks {
		configs = append(configs, hc)
	}
	return configs
}

func (cm *ConfigManager) GetHookConfig(eventType string) (models.HookConfig, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	hc, ok := cm.data.Hooks[eventType]
	return hc, ok
}

func (cm *ConfigManager) SetHookEnabled(eventType string, enabled bool) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	hc, ok := cm.data.Hooks[eventType]
	if !ok {
		return nil
	}
	hc.Enabled = enabled
	cm.data.Hooks[eventType] = hc
	return cm.saveUnsafe()
}

func (cm *ConfigManager) SetHookSound(eventType string, soundFile string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	hc, ok := cm.data.Hooks[eventType]
	if !ok {
		return nil
	}
	hc.SoundFile = soundFile
	cm.data.Hooks[eventType] = hc
	return cm.saveUnsafe()
}
