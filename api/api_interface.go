package api

type LexiconService interface {
	GetAllWords() ([]string, string, error)

	SearchWords(query string) ([]string, string, error)

	GetDefinition(word string) (string, string, error)
}
