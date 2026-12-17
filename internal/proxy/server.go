package proxy

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"

	"go-lavaproxy/internal/auth"
	"go-lavaproxy/internal/config"

	"github.com/gin-gonic/gin"
)

const (
	defaultHost = "0.0.0.0"
	defaultPort = 2333
)

type Server struct {
	lavalink *config.LavalinkStruct
}

func ProxyServer(lavalink *config.LavalinkStruct) *Server {
	return &Server{lavalink: lavalink}
}

func (s *Server) Start(cfg *config.ConfigStruct) error {
	if s.lavalink == nil {
		return fmt.Errorf("lavalink configuration is required")
	}

	scheme := "http"
	if s.lavalink.Secure {
		scheme = "https"
	}
	target := &url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(s.lavalink.Host, strconv.Itoa(s.lavalink.Port)),
	}

	reverseProxy := httputil.NewSingleHostReverseProxy(target)
	baseDirector := reverseProxy.Director
	reverseProxy.Director = func(req *http.Request) {
		baseDirector(req)
		req.Host = target.Host
		req.Header.Set("Authorization", s.lavalink.Password)
		log.Printf("[Proxy] %s %s -> %s (%s)", req.Method, req.URL.Path, s.lavalink.Name, target)
	}

	router := gin.Default()
	router.Any("/*proxyPath", auth.CheckAuth(), func(c *gin.Context) {
		reverseProxy.ServeHTTP(c.Writer, c.Request)
	})

	host, port := defaultHost, defaultPort
	if cfg != nil {
		if cfg.Host != nil {
			host = *cfg.Host
		}
		if cfg.Port != nil {
			port = *cfg.Port
		}
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	log.Printf("[Proxy] Lavalink node %q listening on %s", s.lavalink.Name, addr)

	return router.Run(addr)
}
