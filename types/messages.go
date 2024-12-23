package types

type RequestType string

const (
	GetAllWords   RequestType = "GET_ALL_WORDS"
	SearchWords   RequestType = "SEARCH_WORDS"
	GetDefinition RequestType = "GET_DEFINITION"
)

type LexRequest struct {
	CorrelationID string         `json:"correlation_id"`
	Type          RequestType    `json:"type"`
	APIName       string         `json:"api_name"`
	Payload       RequestPayload `json:"payload"`
}

type RequestPayload struct {
	Word        string `json:"word,omitempty"`
	SearchQuery string `json:"search_query,omitempty"`
}

type LexResponse struct {
	CorrelationID string          `json:"correlation_id"`
	Type          RequestType     `json:"type"`
	APIName       string          `json:"api_name"`
	Payload       ResponsePayload `json:"payload,omitempty"`
	Error         string          `json:"error,omitempty"`
}

type ResponsePayload struct {
	Word          string   `json:"word,omitempty"`
	Definition    string   `json:"definition,omitempty"`
	Words         []string `json:"words,omitempty"`
	SearchResults []string `json:"search_results,omitempty"`
}
