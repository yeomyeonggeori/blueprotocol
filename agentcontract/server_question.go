package agentcontract

import "encoding/json"

type ServerQuestion struct {
	InputRequests json.RawMessage `json:"inputRequests"`
	RequestState  string          `json:"requestState,omitempty"`
}
