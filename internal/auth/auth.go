package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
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
	auUrl = os.Getenv("AUTH_URL")
	auKey = os.Getenv("AUTH_KEY")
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
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Fail to send POST status: %d", resp.StatusCode)
	}

	var authResp AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return false, fmt.Errorf("Unmarshal error: %w", err)
	}
	return authResp.Success, nil
}

func CheckAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientToken := c.GetHeader("Authorization")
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
		if err != nil || !isValid {
			log.Printf("[Auth Failed] Unauthorized token, err: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Unauthorized with token",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
