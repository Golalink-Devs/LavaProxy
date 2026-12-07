package main

import (
	"fmt"
	"log"

	"go-lavaproxy/internal/auth"
	"go-lavaproxy/internal/config"
	"go-lavaproxy/internal/proxy"
)

func fatalError(format string, v ...any) {
	log.Printf("[Fatal] "+format, v...)
	fmt.Println("\nPress Enter to exit...")
	var input string
	fmt.Scanln(&input)
	log.Fatalln()
}

func main() {
	if err := auth.Validate(); err != nil {
		log.Fatalf("Invalid authentication configuration: %v", err)
	}

	targetLava, err := config.LoadLavalink(config.LavalinkConfig)
	if err != nil || targetLava == nil {
		fatalError("Lavalink or config is empty: %v", err)
	}

	configSetting, err := config.LoadConfig(config.ConfigFile)
	if err != nil {
		fatalError("[Notice] Failed to load %s, using defaults: %v", config.ConfigFile, err)
	}

	server := proxy.ProxyServer(targetLava)
	if err := server.Start(configSetting); err != nil {
		fatalError("Server run error: %v", err)
	}
}
