package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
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

func authPost(clientPassword string) (bool, error) {
	if auUrl == "" || auKey == "" {
		return false, fmt.Errorf("failed to find secret (AUTH_URL or AUTH_KEY)")
	}

	formattedKey := auKey
	if !strings.HasPrefix(auKey, "Bearer ") && auKey != "" {
		formattedKey = "Bearer " + auKey
	}

	data := RequestBody{
		Authorization: formattedKey,
		Password:      clientPassword,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return false, fmt.Errorf("JSON pack error: %w", err)
	}

	resp, err := http.Post(auUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, fmt.Errorf("send POST error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return false, fmt.Errorf("fail to send POST status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("read response error: %w", err)
	}

	var authResp AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return false, fmt.Errorf("unmarshal error: %w", err)
	}

	return authResp.Success, nil
}

func CheckAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientPassword := c.GetHeader("Authorization")
		if !checkFormation(clientPassword) {
			log.Printf("[Auth Failed] Invalid password format")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Invalid with password",
			})
			c.Abort()
			return
		}

		isValid, err := authPost(clientPassword)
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
