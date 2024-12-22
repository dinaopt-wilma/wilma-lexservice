package config

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type APIConfig struct {
	Name    string `json:"name"`
	BaseURL string `json:"baseURL"`
	Key     string `json:"key,omitempty"`
	Enabled bool   `json:"enabled"`
}

type Config struct {
	RabbitMQ struct {
		URL   string
		Queue string
	}
	Cache struct {
		DefaultExpiration time.Duration
		CleanupInterval   time.Duration
	}
	APIs    map[string]APIConfig
	Service struct {
		Name     string
		LogLevel string
	}
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables only")
	}

	config := &Config{}

	// RabbitMQ Configuration
	config.RabbitMQ.URL = getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	config.RabbitMQ.Queue = getEnv("RABBITMQ_QUEUE", "lexserv.request")

	// Cache Configuration
	defaultExp := getEnvAsInt("CACHE_DEFAULT_EXPIRATION", 5)
	cleanupInt := getEnvAsInt("CACHE_CLEANUP_INTERVAL", 10)

	config.Cache.DefaultExpiration = time.Duration(defaultExp) * time.Minute
	config.Cache.CleanupInterval = time.Duration(cleanupInt) * time.Minute

	// Service Configuration
	config.Service.Name = getEnv("SERVICE_NAME", "lexserv")
	config.Service.LogLevel = getEnv("LOG_LEVEL", "info")

	// Load APIs configuration
	if err := config.loadAPIs(); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) loadAPIs() error {
	c.APIs = make(map[string]APIConfig)

	apisJSON := getEnv("APIS_CONFIG", "")
	if apisJSON != "" {
		var apisList []APIConfig
		if err := json.Unmarshal([]byte(apisJSON), &apisList); err != nil {
			return err
		}
		for _, api := range apisList {
			c.APIs[api.Name] = api
		}
	} else {
		apiNames := strings.Split(getEnv("API_NAMES", ""), ",")
		for _, name := range apiNames {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}

			prefix := "API_" + strings.ToUpper(name) + "_"
			api := APIConfig{
				Name:    name,
				BaseURL: getEnv(prefix+"BASE_URL", ""),
				Key:     getEnv(prefix+"KEY", ""),
				Enabled: getEnvAsBool(prefix+"ENABLED", true),
			}

			if api.BaseURL != "" {
				c.APIs[name] = api
			}
		}
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
