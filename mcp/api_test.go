package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPhraseSummaryOmitsSourceURL(t *testing.T) {
	var summary PhraseSummary
	if err := json.Unmarshal([]byte(`{
		"phrase":"It stood up to scrutiny.",
		"headwords":[{
			"text":"stood up to scrutiny",
			"canonical":"stand up to scrutiny",
			"meaning":"remained convincing",
			"source_url":"https://example.com/dictionary"
		}]
	}`), &summary); err != nil {
		t.Fatalf("unmarshal phrase summary: %v", err)
	}

	encoded, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("marshal phrase summary: %v", err)
	}
	if strings.Contains(string(encoded), "source_url") {
		t.Fatalf("phrase summary exposed source_url: %s", encoded)
	}
	if len(summary.Headwords) != 1 || summary.Headwords[0].Meaning != "remained convincing" {
		t.Fatalf("summary lost model-facing headword fields: %+v", summary)
	}
}
