package main

import (
	"strings"
	"testing"
)

func TestPhraseChoicesUsesVocabularyBuddyIdentity(t *testing.T) {
	if phraseChoicesTemplateURI != "ui://vocabulary-buddy/phrase-choices-v3.html" {
		t.Fatalf("phrase choices URI = %q", phraseChoicesTemplateURI)
	}

	for _, want := range []string{
		"Vocabulary Buddy phrase choices",
		"vocabulary-buddy-phrase-choices",
		"Saved privately with Vocabulary Buddy",
	} {
		if !strings.Contains(phraseChoicesHTML, want) {
			t.Errorf("embedded phrase choices UI does not contain %q", want)
		}
	}
}

func TestPhraseChoicesUsesConfiguredWidgetDomain(t *testing.T) {
	contents := phraseChoicesResourceContents("https://mcp.example.com")
	ui, ok := contents.Meta["ui"].(map[string]any)
	if !ok {
		t.Fatalf("ui metadata = %#v", contents.Meta["ui"])
	}
	if got := ui["domain"]; got != "https://mcp.example.com" {
		t.Fatalf("widget domain = %q, want configured MCP origin", got)
	}
}
