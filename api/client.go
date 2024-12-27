package api

import (
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/util"
	"net/http"
	"regexp"
	"strings"
	"time"

	parser "github.com/Shieldine/go-wiktionary-parser"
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
	res, err := parser.SearchWordsForLanguage(query, "de")
	if err != nil {
		return nil, "", err
	}

	return res, "https://de.wiktionary.org", nil
}

func (api *WiktionaryAPI) GetDefinition(word string) (string, string, error) {
	res, err := parser.FetchAndParseArticleForWord(word, "de")
	if err != nil {
		return "", "", err
	}

	definitions := res.WordInfo.(*parser.GermanWordInfo).Definitions

	if len(definitions) == 0 {
		return "", "", fmt.Errorf("wiktionary definitions not found for word: %s", word)
	}

	re := regexp.MustCompile(`\[\d+]`)
	def := re.ReplaceAllString(definitions[0], "")

	return def, "de.wiktionary.org", nil
}
