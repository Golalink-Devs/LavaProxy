package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	requestTimeout  = 3 * time.Second
	maxResponseSize = 8 << 10
)

type RequestBody struct {
	Token string `json:"token"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

var (
	authURL    string
	authKey    string
	httpClient = &http.Client{Timeout: requestTimeout}

	errMissingConfig = errors.New("AUTH_API and AUTH_KEY are required")
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("[Auth] .env file not found, reading from system environment")
	}
	authURL = strings.TrimSpace(os.Getenv("AUTH_API"))
	authKey = strings.TrimSpace(os.Getenv("AUTH_KEY"))
}

// Validate checks the authentication settings before the proxy starts.
func Validate() error {
	if authURL == "" || authKey == "" {
		return errMissingConfig
	}
	return nil
}

func verifyToken(token string) (bool, error) {
	if err := Validate(); err != nil {
		return false, err
	}

	payload, err := json.Marshal(RequestBody{Token: token})
	if err != nil {
		return false, fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, authURL, bytes.NewReader(payload))
	if err != nil {
		return false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Admin-Key", authKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return false, fmt.Errorf("read response: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return false, nil
	default:
		return false, fmt.Errorf("authentication service returned HTTP %d", resp.StatusCode)
	}

	var result AuthResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("decode response: %w", err)
	}
	return result.Success, nil
}

func CheckAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimSpace(c.GetHeader("Authorization"))
		if token == "" {
			log.Print("[Auth] rejected: missing Authorization header")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Missing authorization token",
			})
			return
		}

		valid, err := verifyToken(token)
		if err != nil {
			log.Printf("[Auth] authentication service error: %v", err)
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error":   "Bad Gateway",
				"message": "Authentication service unavailable",
			})
			return
		}
		if !valid {
			log.Print("[Auth] rejected: invalid token (if all tokens fail, verify AUTH_KEY matches ProxyAuth ADMIN_KEY)")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Invalid authorization token",
			})
			return
		}
		c.Next()
	}
}
