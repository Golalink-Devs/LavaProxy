package proxy

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"go-lavaproxy/internal/auth"
	"go-lavaproxy/internal/config"

	"github.com/gin-gonic/gin"
)

type Server struct {
	targetLava *config.LavalinkStruct
}

func ProxyServer(targetLava *config.LavalinkStruct) *Server {
	return &Server{
		targetLava: targetLava,
	}
}

func (s *Server) Start(configSetting *config.ConfigStruct) error {
	targetLava := s.targetLava
	scheme := "http"
	if targetLava.Secure {
		scheme = "https"
	}
	lavalinkTargetURL := fmt.Sprintf("%s://%s:%d", scheme, targetLava.Host, targetLava.Port)

	target, err := url.Parse(lavalinkTargetURL)
	if err != nil {
		log.Fatalf("[Proxy] Lavalink URL error: %v", err)
	}

	// Make map
	allowedProxyPasswords := make(map[string]bool)
	if configSetting != nil && configSetting.Users != nil {
		for _, u := range *configSetting.Users {
			allowedProxyPasswords[u] = true
		}
	}

	uc := len(allowedProxyPasswords)
	log.Printf("[Proxy] Load users: %d", uc)

	r := gin.Default()

	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host

		// Lavalink authorization
		req.Header.Set("Authorization", targetLava.Password)

		log.Printf("[Proxy] Toward %s (%s): %s %s", targetLava.Name, lavalinkTargetURL, req.Method, req.URL.Path)
	}

	// Websocket & Proxy Route
	r.Any("/*proxyPath", auth.CheckAuth(), func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	})

	port := 8080
	host := "0.0.0.0"
	if configSetting != nil {
		if configSetting.Port != nil {
			port = *configSetting.Port
		}
		if configSetting.Host != nil {
			host = *configSetting.Host
		}
	}

	listenAddress := fmt.Sprintf("%s:%d", host, port)
	log.Printf("[Proxy] Lavalink Proxy Node [%s], Listening to: %s", targetLava.Name, listenAddress)

	return r.Run(listenAddress)
}
