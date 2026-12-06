package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type RequestBody struct {
	Authorization string `json:"authorization"`
	Password      string `json:"password"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

const (
	proxyAuthMode            = "proxyauth"
	maxProxyAuthResponseSize = 4 << 10
)

var proxyAuthClient = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type authConfig struct {
	mode string
	url  string
	key  string
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("[Auth Init] Notice: .env file not found, reading from system env vars")
	}
}

func checkFormation(clientPassword string) bool {
	if !strings.Contains(clientPassword, ":") {
		return false
	}
	splited := strings.Split(clientPassword, ":")
	if len(splited) != 2 {
		return false
	}
	passwordSplited := splited[1]
	return utf8.RuneCountInString(passwordSplited) == 10
}

func (cfg authConfig) verify(ctx context.Context, clientPassword string) (bool, error) {
	switch cfg.mode {
	case proxyAuthMode:
		return cfg.verifyProxyAuth(ctx, clientPassword)
	case "":
		return cfg.verifyLegacy(ctx, clientPassword)
	default:
		return false, fmt.Errorf("unsupported AUTH_MODE %q", cfg.mode)
	}
}

func (cfg authConfig) verifyProxyAuth(ctx context.Context, clientPassword string) (bool, error) {
	if cfg.url == "" {
		return false, fmt.Errorf("AUTH_URL is required")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.url, nil)
	if err != nil {
		return false, fmt.Errorf("create ProxyAuth request: %w", err)
	}
	req.Header.Set("Authorization", clientPassword)

	resp, err := proxyAuthClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("send ProxyAuth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("ProxyAuth returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxProxyAuthResponseSize+1))
	if err != nil {
		return false, fmt.Errorf("read ProxyAuth response: %w", err)
	}
	if len(body) > maxProxyAuthResponseSize {
		return false, fmt.Errorf("ProxyAuth response exceeds size limit")
	}

	var result struct {
		Status string `json:"status"`
		Code   string `json:"code"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("decode ProxyAuth response: %w", err)
	}
	return result.Status == "ok" && result.Code == "success", nil
}

func (cfg authConfig) verifyLegacy(ctx context.Context, clientPassword string) (bool, error) {
	if cfg.url == "" || cfg.key == "" {
		return false, fmt.Errorf("failed to find secret (AUTH_URL or AUTH_KEY)")
	}

	formattedKey := cfg.key
	if !strings.HasPrefix(formattedKey, "Bearer ") {
		formattedKey = "Bearer " + formattedKey
	}

	data := RequestBody{
		Authorization: formattedKey,
		Password:      clientPassword,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return false, fmt.Errorf("JSON pack error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.url, bytes.NewReader(jsonData))
	if err != nil {
		return false, fmt.Errorf("create auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("Send POST error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Fail to send POST status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("Read response error: %w", err)
	}

	var authResp AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return false, fmt.Errorf("Unmarshal error: %w", err)
	}

	return authResp.Success, nil
}

func CheckAuth() gin.HandlerFunc {
	cfg := authConfig{
		mode: os.Getenv("AUTH_MODE"),
		url:  os.Getenv("AUTH_URL"),
		key:  os.Getenv("AUTH_KEY"),
	}
	return func(c *gin.Context) {
		clientPassword := c.GetHeader("Authorization")
		if clientPassword == "" || (cfg.mode != proxyAuthMode && !checkFormation(clientPassword)) {
			log.Printf("[Auth Failed] Invalid password format")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Invalid with password",
			})
			c.Abort()
			return
		}

		isValid, err := cfg.verify(c.Request.Context(), clientPassword)
		if err != nil || !isValid {

			log.Printf("[Auth Failed] Unauthorized password, err: %v", err)

			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Unauthorized with password",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
