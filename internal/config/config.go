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
	Port  *int      `json:"port"`
	Host  *string   `json:"host"`
	Users *[]string `json:"users"`
}

const (
	LavalinkConfig string = "lavalink.json"
	ConfigFile     string = "config.json"
)

func LoadLavalink(filePath string) (*LavalinkStruct, error) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("Load config error: %w", err)
	}

	var cfgs LavalinkStruct
	err = json.Unmarshal(fileData, &cfgs)
	if err != nil {
		return nil, fmt.Errorf("Decode JSON error: %w", err)
	}

	return &cfgs, nil
}

func LoadConfig(filePath string) (*ConfigStruct, error) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("Load config error: %w", err)
	}

	var cfgs ConfigStruct
	err = json.Unmarshal(fileData, &cfgs)
	if err != nil {
		return nil, fmt.Errorf("Decode JSON error: %w", err)
	}

	return &cfgs, nil
}
