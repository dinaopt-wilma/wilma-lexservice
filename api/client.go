package api

import (
	"encoding/json"
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/util"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
)

// helper function for wiktionary parsing
func extractFirstDefinition(wikiText string) string {
	re := regexp.MustCompile(`(?s)Bedeutungen:\n\[1](.*?)(\n|$)`)
	matches := re.FindStringSubmatch(wikiText)

	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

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

		// Create appropriate service based on API name
		var service LexiconService
		switch name {
		case "wiktionary":
			service = NewWiktionaryAPI(cfg)
		case "udb":
			service = NewUmweltdatenbankAPI(cfg)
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

type UmweltdatenbankAPI struct {
	config  config.APIConfig
	client  *http.Client
	scraper *util.UDBScraper
}

func NewUmweltdatenbankAPI(cfg config.APIConfig) *UmweltdatenbankAPI {
	return &UmweltdatenbankAPI{
		config:  cfg,
		client:  &http.Client{Timeout: 10 * time.Second},
		scraper: util.NewUDBScraper(),
	}
}

func (api *UmweltdatenbankAPI) GetAllWords() ([]string, string, error) {
	words, err := api.scraper.GetAllWords()

	if err != nil {
		fmt.Errorf("UDB: error while getting all words: %s", err)
		return nil, "", err
	}

	return words, "umweltdatenbank.de", nil
}

func (api *UmweltdatenbankAPI) SearchWords(query string) ([]string, string, error) {
	words, err := api.scraper.SearchWords(query)

	if err != nil {
		fmt.Errorf("UDB: error while searching for words words: %s", err)
		return nil, "", err
	}

	return words, "umweltdatenbank.de", nil
}

func (api *UmweltdatenbankAPI) GetDefinition(word string) (string, string, error) {
	definition, source, err := api.scraper.GetDefinition(word)

	if err != nil {
		fmt.Errorf("UDB: error while fetching definition: %s", err)
		return "", "", err
	}

	return definition, source, nil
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
	baseURL, err := url.Parse(api.config.BaseURL)
	if err != nil {
		log.Fatalf("Invalid base URL: %v", err)
	}

	params := url.Values{}
	params.Add("action", "opensearch")
	params.Add("format", "json")
	params.Add("search", query)
	params.Add("limit", "10")

	baseURL.RawQuery = params.Encode()
	u := baseURL.String()

	resp, err := api.client.Get(u)
	if err != nil {
		return nil, "", fmt.Errorf("error while querying data: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("error while reading the response: %v", err)
	}

	var result []interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", fmt.Errorf("error while parsing JSON: %v", err)
	}

	if len(result) < 2 {
		return nil, "", fmt.Errorf("invalid response")
	}

	suggestions, ok := result[1].([]interface{})
	if !ok {
		return nil, "", fmt.Errorf("error while extracting the suggestions")
	}

	words := make([]string, len(suggestions))
	for i, suggestion := range suggestions {
		words[i] = suggestion.(string)
	}

	return words, "https://de.wiktionary.org", nil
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

	body, err := io.ReadAll(resp.Body)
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

		definition := extractFirstDefinition(extract)

		if ok && definition != "" {
			return definition, "https://de.wiktionary.org", nil
		}
	}

	return "", "", fmt.Errorf("no definition found for word: %s", word)
}
