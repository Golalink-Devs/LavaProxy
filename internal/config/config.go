package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type LavalinkStruct struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	Secure   bool   `json:"secure"`
}

type ConfigStruct struct {
	Port *int    `json:"port"`
	Host *string `json:"host"`
}

const (
	LavalinkConfigFile = "lavalink.json"
	ServerConfigFile   = "config.json"
)

func LoadLavalink(filePath string) (*LavalinkStruct, error) {
	var cfg LavalinkStruct
	if err := loadJSON(filePath, &cfg); err != nil {
		return nil, err
	}
	if cfg.Host == "" || cfg.Port <= 0 || cfg.Port > 65535 {
		return nil, fmt.Errorf("%s: host and a valid port are required", filePath)
	}
	return &cfg, nil
}

func LoadConfig(filePath string) (*ConfigStruct, error) {
	var cfg ConfigStruct
	if err := loadJSON(filePath, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func loadJSON(filePath string, v any) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", filePath, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("decode %s: %w", filePath, err)
	}
	return nil
}
