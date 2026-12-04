package model

import (
	"context"
	"encoding/json"
)

type EndpointError struct {
	StatusCode int
	Refusal    string
	Reason     error
}

func AnsweredEndpointError(statusCode int, body []byte, reason error) EndpointError {
	return EndpointError{StatusCode: statusCode, Refusal: refusalOf(body), Reason: reason}
}

func (endpointError EndpointError) Error() string {
	return endpointError.Reason.Error()
}

func (endpointError EndpointError) Unwrap() error {
	return endpointError.Reason
}

func (endpointError EndpointError) WasReached() bool {
	return endpointError.StatusCode != 0
}

func UnreachedEndpointError(ctx context.Context, reason error) error {
	if ctx.Err() != nil {
		return reason
	}
	return EndpointError{Reason: reason}
}

func refusalOf(body []byte) string {
	var answer struct {
		Error any `json:"error"`
	}
	if json.Unmarshal(body, &answer) != nil {
		return ""
	}
	refusal, isText := answer.Error.(string)
	if !isText {
		return ""
	}
	return refusal
}
