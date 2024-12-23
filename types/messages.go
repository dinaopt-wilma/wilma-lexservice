package types

type RequestType string

const (
	GetAllWords   RequestType = "GET_ALL_WORDS"
	SearchWords   RequestType = "SEARCH_WORDS"
	GetDefinition RequestType = "GET_DEFINITION"
)

type LexRequest struct {
	CorrelationID string         `json:"correlationId"`
	Type          RequestType    `json:"type"`
	APIName       string         `json:"apiName"`
	Payload       RequestPayload `json:"payload"`
}

type RequestPayload struct {
	Word        string `json:"word,omitempty"`
	SearchQuery string `json:"searchQuery,omitempty"`
}

type LexResponse struct {
	CorrelationID string          `json:"correlationId"`
	Type          RequestType     `json:"type"`
	APIName       string          `json:"apiName"`
	Payload       ResponsePayload `json:"payload,omitempty"`
	Error         string          `json:"error,omitempty"`
}

type ResponsePayload struct {
	Word          string   `json:"word,omitempty"`
	Definition    string   `json:"definition,omitempty"`
	Words         []string `json:"words,omitempty"`
	SearchResults []string `json:"searchResults,omitempty"`
	Source        string   `json:"source,omitempty"`
}
