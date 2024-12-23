package api

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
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
		case "wiktionary":
			service = NewWiktionaryAPI(cfg)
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

type WiktionaryAPI struct {
	config config.APIConfig
	client *http.Client
}

func NewWiktionaryAPI(cfg config.APIConfig) *WiktionaryAPI {
	return &WiktionaryAPI{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (api *WiktionaryAPI) GetAllWords() ([]string, string, error) {
	return nil, "", fmt.Errorf("GetAllWords is not supported by Wiktionary API")
}

func (api *WiktionaryAPI) SearchWords(query string) ([]string, string, error) {
	return nil, "", fmt.Errorf("SearchWords is not supported by Wiktionary API")
}

func (api *WiktionaryAPI) GetDefinition(word string) (string, string, error) {
	baseURL, err := url.Parse(api.config.BaseURL)
	if err != nil {
		log.Fatalf("Invalid base URL: %v", err)
	}

	queryParams := url.Values{}
	queryParams.Add("action", "query")
	queryParams.Add("format", "json")
	queryParams.Add("titles", word)
	queryParams.Add("prop", "extracts")
	queryParams.Add("explaintext", "1")
	queryParams.Add("redirects", "1")

	baseURL.RawQuery = queryParams.Encode()
	u := baseURL.String()

	log.Printf("Sending request to Wiktionary: %s", u)

	resp, err := api.client.Get(u)
	if err != nil {
		return "", "", fmt.Errorf("error while fetching a definition: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("error while parsing the response: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", "", fmt.Errorf("error while parsing JSON: %v", err)
	}

	query, ok := result["query"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("invalid response: 'query' missing")
	}

	pages, ok := query["pages"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("invalid response: 'pages' missing")
	}

	for _, page := range pages {
		pageData, ok := page.(map[string]interface{})
		if !ok {
			continue
		}

		extract, ok := pageData["extract"].(string)
		if ok {
			return extract, "de.wiktionary.org", nil
		}
	}

	return "", "", fmt.Errorf("no definition found for word: %s", word)
}
