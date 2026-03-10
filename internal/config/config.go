package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"claude-hooks-listener/internal/models"
)

type ConfigData struct {
	Hooks       map[string]models.HookConfig `json:"hooks"`
	WebhookPort int                          `json:"webhookPort"`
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

	// Ensure all event types exist; persist if new types were added
	needsSave := cm.ensureAllEventTypes()

	// Normalize missing webhook port (e.g., upgrading from older config)
	if cm.data.WebhookPort == 0 {
		cm.data.WebhookPort = 3067
		needsSave = true
	}

	if needsSave {
		return cm.saveUnsafe()
	}
	return nil
}

func (cm *ConfigManager) initDefaults() {
	cm.data.Hooks = make(map[string]models.HookConfig)
	for _, hc := range models.DefaultHookConfigs {
		cm.data.Hooks[hc.EventType] = hc
	}
	cm.data.WebhookPort = 3067
}

func (cm *ConfigManager) ensureAllEventTypes() bool {
	added := false
	for _, hc := range models.DefaultHookConfigs {
		if _, exists := cm.data.Hooks[hc.EventType]; !exists {
			cm.data.Hooks[hc.EventType] = hc
			added = true
		}
	}
	return added
}

// saveUnsafe writes the entire config to disk. This performs a full rewrite on
// every call, which is a known trade-off: for a desktop app with infrequent
// writes (user toggles), the simplicity outweighs the cost of adding a
// debounced/batched save mechanism.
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
		return fmt.Errorf("unknown event type: %s", eventType)
	}
	hc.Enabled = enabled
	cm.data.Hooks[eventType] = hc
	return cm.saveUnsafe()
}

func (cm *ConfigManager) GetWebhookPort() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.data.WebhookPort
}

func (cm *ConfigManager) SetWebhookPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.data.WebhookPort = port
	return cm.saveUnsafe()
}

func (cm *ConfigManager) SetHookSound(eventType string, soundFile string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	hc, ok := cm.data.Hooks[eventType]
	if !ok {
		return fmt.Errorf("unknown event type: %s", eventType)
	}
	hc.SoundFile = soundFile
	cm.data.Hooks[eventType] = hc
	return cm.saveUnsafe()
}
