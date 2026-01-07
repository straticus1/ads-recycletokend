package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	LogLevel         string        `json:"log_level"`
	CheckInterval    time.Duration `json:"check_interval"`
	RefreshThreshold time.Duration `json:"refresh_threshold"`
	HTTPPort         int           `json:"http_port"`
	HTTPHost         string        `json:"http_host"`
	PIDFile          string        `json:"pid_file"`
	LogFile          string        `json:"log_file"`
	Tokens           []TokenConfig `json:"tokens"`
}

type TokenConfig struct {
	Name     string                 `json:"name"`
	Provider string                 `json:"provider"`
	Config   map[string]interface{} `json:"config"`
	Enabled  bool                   `json:"enabled"`
}

func DefaultConfig() *Config {
	return &Config{
		LogLevel:         "info",
		CheckInterval:    5 * time.Minute,
		RefreshThreshold: 30 * time.Minute,
		HTTPPort:         8765,
		HTTPHost:         "127.0.0.1",
		PIDFile:          filepath.Join(os.Getenv("HOME"), ".ads-recycletokend", "ads-recycletokend.pid"),
		LogFile:          filepath.Join(os.Getenv("HOME"), ".ads-recycletokend", "ads-recycletokend.log"),
		Tokens:           []TokenConfig{},
	}
}

func GetConfigPath() string {
	if path := os.Getenv("ADS_RECYCLETOKEND_CONFIG"); path != "" {
		return path
	}

	homePath := filepath.Join(os.Getenv("HOME"), ".ads-recycletokend", "config.json")
	if _, err := os.Stat(homePath); err == nil {
		return homePath
	}

	etcPath := "/etc/ads-recycletokend/config.json"
	if _, err := os.Stat(etcPath); err == nil {
		return etcPath
	}

	return homePath
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
