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
