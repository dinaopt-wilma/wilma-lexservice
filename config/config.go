package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type APIConfig struct {
	Name    string
	BaseURL string
	Key     string
	Enabled bool
}

type Config struct {
	RabbitMQ struct {
		URL            string
		Queue          string
		ReconnectDelay time.Duration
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
	log.Println("Loading configuration...")

	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	config := &Config{}
	config.APIs = make(map[string]APIConfig)

	// RabbitMQ Configuration
	config.RabbitMQ.URL = getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	config.RabbitMQ.Queue = getEnv("RABBITMQ_QUEUE", "lexservice.request")
	config.RabbitMQ.ReconnectDelay = time.Duration(getEnvAsInt("RABBITMQ_RECONNECT_DELAY_MS", 5000)) * time.Millisecond

	// Cache Configuration
	defaultExp := getEnvAsInt("CACHE_DEFAULT_EXPIRATION", 5)
	cleanupInt := getEnvAsInt("CACHE_CLEANUP_INTERVAL", 10)

	config.Cache.DefaultExpiration = time.Duration(defaultExp) * time.Minute
	config.Cache.CleanupInterval = time.Duration(cleanupInt) * time.Minute

	// Service Configuration
	config.Service.Name = getEnv("SERVICE_NAME", "lexservice")
	config.Service.LogLevel = getEnv("LOG_LEVEL", "info")

	// Load APIs configuration
	if err := config.loadAPIs(); err != nil {
		return nil, err
	}

	// Log the configuration
	config.logConfig()

	return config, nil
}

func (c *Config) loadAPIs() error {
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

		c.APIs[name] = api
	}
	return nil
}

func (c *Config) logConfig() {
	log.Printf("Service Name: %s", c.Service.Name)
	log.Printf("Service LogLevel: %s", c.Service.LogLevel)
	log.Printf("RabbitMQ URL: %s", c.RabbitMQ.URL)
	log.Printf("RabbitMQ Queue: %s", c.RabbitMQ.Queue)
	log.Printf("RabbitMQ ReconnectDelay: %v", c.RabbitMQ.ReconnectDelay)
	log.Printf("Cache DefaultExpiration: %v", c.Cache.DefaultExpiration)
	log.Printf("Cache CleanupInterval: %v", c.Cache.CleanupInterval)

	for name, api := range c.APIs {
		log.Printf("API Config:\n\t\t\tName: %s \n\t\t\tBaseURL: %s \n\t\t\tEnabled: %v",
			name, api.BaseURL, api.Enabled)
	}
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
