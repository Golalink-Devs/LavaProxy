package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type RequestBody struct {
	Token string `json:"token"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

var (
	auUrl string
	auKey string
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("[Auth Init] Notice: .env file not found, reading from system env vars")
	}
	auUrl = strings.TrimSpace(os.Getenv("AUTH_URL"))
	auKey = strings.TrimSpace(os.Getenv("AUTH_KEY"))
}

// Validate checks the authentication settings before the proxy starts.
func Validate() error {
	if auUrl == "" || auKey == "" {
		return fmt.Errorf("AUTH_URL and AUTH_KEY are required")
	}
	u, err := url.Parse(auUrl)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("AUTH_URL must be an absolute HTTP(S) URL without credentials, query or fragment")
	}
	if !strings.HasSuffix(u.Path, "/auth/verify") || u.RawPath != "" {
		return fmt.Errorf("AUTH_URL must point to /auth/verify (without a trailing slash)")
	}
	return nil
}

func authPost(clientToken string) (bool, error) {
	if auUrl == "" || auKey == "" {
		return false, fmt.Errorf("Failed to find secret (AUTH_URL or AUTH_KEY)")
	}

	jsonData, err := json.Marshal(RequestBody{Token: clientToken})
	if err != nil {
		return false, fmt.Errorf("JSON pack error: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, auUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return false, fmt.Errorf("Build request error: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Admin-Key", auKey)
	hClient := http.Client{Timeout: 3 * time.Second}
	resp, err := hClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("Send POST error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	if err != nil {
		return false, fmt.Errorf("Read response error: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("authentication service returned HTTP %d", resp.StatusCode)
	}

	var authResp AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return false, fmt.Errorf("Unmarshal error: %w", err)
	}
	return authResp.Success, nil
}

func CheckAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientToken := strings.TrimSpace(c.GetHeader("Authorization"))
		if clientToken == "" {
			log.Printf("[Auth Failed] Invalid token")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Invalid with token",
			})
			c.Abort()
			return
		}

		isValid, err := authPost(clientToken)
		if err != nil {
			log.Printf("[Auth Failed] Authentication service error: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Bad Gateway", "message": "Authentication service unavailable"})
			c.Abort()
			return
		}
		if !isValid {
			log.Print("[Auth Failed] Token rejected; verify AUTH_KEY matches ProxyAuth ADMIN_KEY if all tokens fail")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "message": "Unauthorized with token"})
			c.Abort()
			return
		}
		c.Next()
	}
}
