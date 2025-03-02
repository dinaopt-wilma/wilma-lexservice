package implementations

import (
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/util"
)

type CustomDefinitionAPI struct {
	config config.APIConfig
	reader *util.DefinitionReader
}

func NewCustomDefinitionAPI(cfg config.APIConfig) *CustomDefinitionAPI {
	return &CustomDefinitionAPI{
		config: cfg,
		reader: util.NewDefinitionReader(),
	}
}

func (api *CustomDefinitionAPI) GetAllWords() ([]string, string, error) {
	return api.reader.GetAllWords(), "Eigene Definitionen", nil
}

func (api *CustomDefinitionAPI) SearchWords(query string) ([]string, string, error) {
	return nil, "", fmt.Errorf("word search is not yet supported")
}

func (api *CustomDefinitionAPI) GetDefinition(word string) (string, string, error) {
	definition, exists := api.reader.GetDefinition(word)

	if !exists {
		return "", "", fmt.Errorf("definition not found for word %s", word)
	}

	return definition, "Eigene Definition", nil
}
