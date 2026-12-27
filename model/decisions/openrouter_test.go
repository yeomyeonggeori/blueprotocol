package decisions

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yeomyeonggeori/blueprotocol/model"
)

func postedState(t *testing.T, request model.DecisionRequest) json.RawMessage {
	t.Helper()
	var posted struct {
		State json.RawMessage `json:"state"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		body, errorValue := io.ReadAll(httpRequest.Body)
		if errorValue != nil {
			t.Error(errorValue)
		}
		if errorValue := json.Unmarshal(body, &posted); errorValue != nil {
			t.Error(errorValue)
		}
		io.WriteString(responseWriter, `{"answers":{},"usage":{}}`)
	}))
	defer server.Close()
	endpoint := Endpoint{URL: server.URL, ModelName: "test-model", APIKey: "test-key"}
	if _, errorValue := endpoint.DecisionModel().Decide(context.Background(), request); errorValue != nil {
		t.Fatal(errorValue)
	}
	return posted.State
}

func TestABoxAnswerKeepsItsEdges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, _ *http.Request) {
		io.WriteString(responseWriter, `{"answers":{"at":{"type":"box","box":{"top":0.1,"bottom":0.2,"left":0.3,"right":0.4},"confidence":0.7}},"usage":{}}`)
	}))
	defer server.Close()
	request := model.DecisionRequest{Questions: map[string]model.DecisionQuestion{"at": {Type: model.DecisionQuestionTypeBox, Instructions: "the title of the page"}}}

	response, errorValue := Endpoint{URL: server.URL, ModelName: "test-model", APIKey: "test-key"}.DecisionModel().Decide(context.Background(), request)

	if errorValue != nil {
		t.Fatal(errorValue)
	}
	answer := response.Answers["at"]
	if answer.Type != model.DecisionQuestionTypeBox || answer.Box == nil || *answer.Box != (model.DecisionBox{Top: 0.1, Bottom: 0.2, Left: 0.3, Right: 0.4}) {
		t.Fatalf("the box answer reached the caller as %+v", answer)
	}
}

func TestDecideWithoutImagesPostsStateUnchanged(t *testing.T) {
	state := postedState(t, model.DecisionRequest{State: map[string]string{"slide": "one"}})
	if string(state) != `{"slide":"one"}` {
		t.Fatalf("posted state = %s", state)
	}
}

func TestDecideWithImagesPostsContentParts(t *testing.T) {
	request := model.DecisionRequest{
		State: "two slides",
		Images: []model.DecisionImage{
			{MediaType: "image/png", Data: []byte("first")},
			{MediaType: "image/jpeg", Data: []byte("second")},
		},
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		ImageURL struct {
			URL string `json:"url"`
		} `json:"image_url"`
	}
	if errorValue := json.Unmarshal(postedState(t, request), &parts); errorValue != nil {
		t.Fatal(errorValue)
	}
	if len(parts) != 3 {
		t.Fatalf("posted %d parts, want 3", len(parts))
	}
	if parts[0].Type != "text" || parts[0].Text != "two slides" {
		t.Fatalf("first part = %+v", parts[0])
	}
	if parts[1].Type != "image_url" || parts[1].ImageURL.URL != "data:image/png;base64,Zmlyc3Q=" {
		t.Fatalf("second part = %+v", parts[1])
	}
	if parts[2].Type != "image_url" || parts[2].ImageURL.URL != "data:image/jpeg;base64,c2Vjb25k" {
		t.Fatalf("third part = %+v", parts[2])
	}
}
