package united_test

import (
	"testing"
	"orchestrator/model"
	"encoding/json"
)

func TestRequestSerialization(t *testing.T) {
	r := model.Request {
		Model: "granite4:1b",
		Stream: false,
		Options: model.Options {
			Temperature: 0.0,
		},
		Messages: []model.Message {
			{Role: "user", Content: "Hello"},
		},
	}
	
	jd, e := json.MarshalIndent(r, "", " ")

	if e != nil {
		t.Fatalf("something just happened.... %v", e)
	}

	t.Logf("JSON Generated: \n%s", string(jd))
}

func TestResponseDeserialization(t *testing.T) {
	
	rj := `{
	 "model": "granite4:1b",
	 "response": "Test",
	 "done" : true
	}`

	var r map[string]any

	e := json.Unmarshal([]byte(rj), &r)

	if e != nil {
		t.Fatalf("something just happened...%v", e)
	}

	t.Logf("Response model: %v", r["model"])
	t.Logf("Full response: %v", r)

}
