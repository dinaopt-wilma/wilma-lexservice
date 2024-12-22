package api

import (
	"fmt"
	"net/http"
	"time"

	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
)

// APIManager holds all dictionary service implementations
type APIManager struct {
	services map[string]DictionaryService
}

func NewAPIManager(configs map[string]config.APIConfig) *APIManager {
	services := make(map[string]DictionaryService)

	for name, cfg := range configs {
		if !cfg.Enabled {
			continue
		}

		// Create appropriate service based on API name
		var service DictionaryService
		switch name {
		case "freedictionary":
			service = NewFreeDictionaryAPI(cfg)
		default:
			continue
		}

		services[name] = service
	}

	return &APIManager{services: services}
}

func (m *APIManager) GetService(name string) (DictionaryService, error) {
	service, exists := m.services[name]
	if !exists {
		return nil, fmt.Errorf("API '%s' not found or not enabled", name)
	}
	return service, nil
}

// FreeDictionaryAPI Example implementation for Free Dictionary API
type FreeDictionaryAPI struct {
	config config.APIConfig
	client *http.Client
}

func NewFreeDictionaryAPI(cfg config.APIConfig) *FreeDictionaryAPI {
	return &FreeDictionaryAPI{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (api *FreeDictionaryAPI) GetAllWords() ([]string, error) {
	// Implementation
	return []string{"example", "test"}, nil
}

func (api *FreeDictionaryAPI) SearchWords(query string) ([]string, error) {
	// Implementation
	return []string{"example", "exemplary"}, nil
}

func (api *FreeDictionaryAPI) GetDefinition(word string) (string, error) {
	// Implementation
	return "An example definition", nil
}
