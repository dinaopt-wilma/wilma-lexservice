package implementations

import (
	"fmt"
	parser "github.com/Shieldine/go-wiktionary-parser"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/util"
	"net/http"
	"regexp"
	"time"
)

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
		searchResults, searchErr := parser.SearchWordsForLanguage(word, "de")
		if searchErr != nil || len(searchResults) == 0 {
			return "", "", fmt.Errorf("wiktionary definitions not found for word: %s", word)
		}

		closestWord := searchResults[0]
		lowestDist := util.LevenshteinDistance(word, closestWord)
		for _, w := range searchResults[1:] {
			dist := util.LevenshteinDistance(word, w)
			if dist < lowestDist {
				closestWord = w
				lowestDist = dist
			}
		}

		if lowestDist > 3 {
			return "", "", fmt.Errorf("wiktionary definitions not found for word: %s", word)
		}

		res, err = parser.FetchAndParseArticleForWord(closestWord, "de")
		if err != nil {
			return "", "", fmt.Errorf("wiktionary definitions not found for word: %s", word)
		}
	}

	definitions := res.WordInfo.(*parser.GermanWordInfo).Definitions

	if len(definitions) == 0 {
		return "", "", fmt.Errorf("wiktionary definitions not found for word: %s", word)
	}

	re := regexp.MustCompile(`\[\d+]`)
	def := re.ReplaceAllString(definitions[0], "")

	return def, "de.wiktionary.org", nil
}
