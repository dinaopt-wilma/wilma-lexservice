package api

type DictionaryService interface {
	GetAllWords() ([]string, string, error)

	SearchWords(query string) ([]string, string, error)

	GetDefinition(word string) (string, string, error)
}
