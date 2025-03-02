package api

import (
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/api/implementations"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
)

// APIManager holds all lexicon service implementations
type APIManager struct {
	services map[string]LexiconService
}

func NewAPIManager(configs map[string]config.APIConfig) *APIManager {
	services := make(map[string]LexiconService)

	for name, cfg := range configs {
		if !cfg.Enabled {
			continue
		}

		var service LexiconService
		switch name {
		case "wiktionary":
			service = implementations.NewWiktionaryAPI(cfg)
		case "udb":
			service = implementations.NewUmweltdatenbankAPI(cfg)
		case "custom":
			service = implementations.NewCustomDefinitionAPI(cfg)
		default:
			continue
		}

		services[name] = service
	}

	return &APIManager{services: services}
}

func (m *APIManager) GetService(name string) (LexiconService, error) {
	service, exists := m.services[name]
	if !exists {
		return nil, fmt.Errorf("API '%s' not found or not enabled", name)
	}
	return service, nil
}
