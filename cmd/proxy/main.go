package main

import (
	"log"

	"go-lavaproxy/internal/auth"
	"go-lavaproxy/internal/config"
	"go-lavaproxy/internal/proxy"
)

func main() {
	if err := auth.Validate(); err != nil {
		log.Fatalf("[Fatal] invalid authentication configuration: %v", err)
	}

	lavalinkCfg, err := config.LoadLavalink(config.LavalinkConfigFile)
	if err != nil {
		log.Fatalf("[Fatal] failed to load %s: %v", config.LavalinkConfigFile, err)
	}

	serverCfg, err := config.LoadConfig(config.ServerConfigFile)
	if err != nil {
		log.Printf("[Notice] failed to load %s, using defaults: %v", config.ServerConfigFile, err)
	}

	server := proxy.ProxyServer(lavalinkCfg)
	if err := server.Start(serverCfg); err != nil {
		log.Fatalf("[Fatal] server stopped: %v", err)
	}
}
