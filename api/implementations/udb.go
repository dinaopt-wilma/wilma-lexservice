package implementations

import (
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/util"
	"net/http"
	"time"
)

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
		_ = fmt.Errorf("UDB: error while getting all words: %s", err)
		return nil, "", err
	}

	return words, "umweltdatenbank.de", nil
}

func (api *UmweltdatenbankAPI) SearchWords(query string) ([]string, string, error) {
	words, err := api.scraper.SearchWords(query)

	if err != nil {
		_ = fmt.Errorf("UDB: error while searching for words words: %s", err)
		return nil, "", err
	}

	return words, "umweltdatenbank.de", nil
}

func (api *UmweltdatenbankAPI) GetDefinition(word string) (string, string, error) {
	definition, source, err := api.scraper.GetDefinition(word)
	if err == nil {
		return definition, source, nil
	}

	words, _ := api.scraper.SearchWords(word)

	if len(words) > 0 {
		closestWord := words[0]
		lowestDist := util.LevenshteinDistance(word, closestWord)

		for _, w := range words[1:] {
			dist := util.LevenshteinDistance(word, w)
			if dist < lowestDist {
				closestWord = w
				lowestDist = dist
			}
		}

		def, src, err2 := api.scraper.GetDefinition(closestWord)
		if err2 == nil && lowestDist < 4 {
			return def, src, nil
		}
	}

	return "", "", fmt.Errorf("UDB: error while fetching definition: %s", err)
}
