package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type LavalinkStruct struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	Secure   bool   `json:"secure"`
}

type ConfigStruct struct {
	Port *int
	Host *string
}

const LavalinkConfigFile = "lavalink.json"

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

func LoadConfig() (*ConfigStruct, error) {
	_ = godotenv.Load()

	var cfg ConfigStruct
	if host := strings.TrimSpace(os.Getenv("HOST")); host != "" {
		cfg.Host = &host
	}
	if raw := strings.TrimSpace(os.Getenv("PORT")); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port <= 0 || port > 65535 {
			return nil, fmt.Errorf("invalid PORT %q", raw)
		}
		cfg.Port = &port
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
