package api

type DictionaryService interface {
	GetAllWords() ([]string, error)

	SearchWords(query string) ([]string, error)

	GetDefinition(word string) (string, error)
}
