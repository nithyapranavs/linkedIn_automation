package utils

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	LinkedInEmail          string
	LinkedInPassword       string
	ChromeProfilePath      string
	CookieFile             string
	DailyConnectionLimit   int
	DailyMessageLimit      int
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// .env file is optional, continue without it
	}

	email := os.Getenv("LINKEDIN_EMAIL")
	if email == "" {
		return nil, fmt.Errorf("LINKEDIN_EMAIL environment variable is required")
	}

	password := os.Getenv("LINKEDIN_PASSWORD")
	if password == "" {
		return nil, fmt.Errorf("LINKEDIN_PASSWORD environment variable is required")
	}

	config := &Config{
		LinkedInEmail:     email,
		LinkedInPassword: password,
		ChromeProfilePath: os.Getenv("CHROME_PROFILE_PATH"),
		CookieFile:        getEnvOrDefault("COOKIE_FILE", "cookies.json"),
		DailyConnectionLimit: getEnvIntOrDefault("DAILY_CONNECTION_LIMIT", 20),
		DailyMessageLimit:    getEnvIntOrDefault("DAILY_MESSAGE_LIMIT", 10),
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

