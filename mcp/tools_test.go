package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestSamplePhraseOutputDefaultsToCompactMappings(t *testing.T) {
	phrases := []PhraseSummary{{
		Phrase: "The proposal stood up to scrutiny but fell short of expectations.",
		Headwords: []SummaryHeadword{
			{Text: "stood up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remained convincing under examination"},
			{Text: "fell short of expectations", Canonical: "fall short of expectations", Meaning: "did not meet the hoped-for standard"},
		},
	}}

	compact := SamplePhrasesOutput{Phrases: samplePhraseOutput(phrases, false)}
	if len(compact.Phrases) != 1 || len(compact.Phrases[0].Expressions) != 2 {
		t.Fatalf("compact output lost phrase or multi-headword mappings: %#v", compact)
	}
	if compact.Phrases[0].Example != "" {
		t.Fatalf("compact output included saved example: %#v", compact)
	}
	if got := compact.Phrases[0].Expressions[1]; got.Expression != "fell short of expectations" || got.Meaning != "did not meet the hoped-for standard" {
		t.Fatalf("compact output lost expression-to-meaning mapping: %#v", got)
	}

	encoded, err := json.Marshal(compact)
	if err != nil {
		t.Fatal(err)
	}
	for _, unwanted := range []string{phrases[0].Phrase, `"canonical"`, "stand up to scrutiny", `"total"`, `"id"`} {
		if strings.Contains(string(encoded), unwanted) {
			t.Errorf("compact payload contains %q: %s", unwanted, encoded)
		}
	}
}

func TestSamplePhraseOutputCanIncludeExamples(t *testing.T) {
	phrases := []PhraseSummary{{
		Phrase:    "The proposal stood up to scrutiny.",
		Headwords: []SummaryHeadword{{Text: "stood up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remained convincing"}},
	}}

	compact := SamplePhrasesOutput{Phrases: samplePhraseOutput(phrases, false)}
	rich := SamplePhrasesOutput{Phrases: samplePhraseOutput(phrases, true)}
	if rich.Phrases[0].Example != phrases[0].Phrase {
		t.Fatalf("with_examples output omitted saved example: %#v", rich)
	}

	compactJSON, err := json.Marshal(compact)
	if err != nil {
		t.Fatal(err)
	}
	richJSON, err := json.Marshal(rich)
	if err != nil {
		t.Fatal(err)
	}
	if len(richJSON) <= len(compactJSON) {
		t.Fatalf("representative payload sizes: compact=%d bytes, with_examples=%d bytes", len(compactJSON), len(richJSON))
	}
	t.Logf("representative payload sizes: compact=%d bytes, with_examples=%d bytes", len(compactJSON), len(richJSON))
}

func TestSamplePhrasesRejectsUnknownFormat(t *testing.T) {
	_, _, err := samplePhrasesHandler(nil)(context.Background(), nil, SamplePhrasesInput{Format: "verbose"})
	if err == nil || !strings.Contains(err.Error(), "compact or with_examples") {
		t.Fatalf("unknown format error = %v", err)
	}
}

func TestSamplePhrasesHandlerFormatWiring(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want Bearer test-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"phrase":"The proposal stood up to scrutiny.",
			"headwords":[{"text":"stood up to scrutiny","canonical":"stand up to scrutiny","meaning":"remained convincing"}]
		}]`))
	}))
	t.Cleanup(server.Close)

	req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
		"Authorization": []string{"Bearer test-token"},
	}}}
	handler := samplePhrasesHandler(newAPIClient(server.URL))

	_, compact, err := handler(context.Background(), req, SamplePhrasesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if got := compact.Phrases[0].Example; got != "" {
		t.Fatalf("default format example = %q, want omitted", got)
	}

	_, rich, err := handler(context.Background(), req, SamplePhrasesInput{Format: "with_examples"})
	if err != nil {
		t.Fatal(err)
	}
	if got := rich.Phrases[0].Example; got != "The proposal stood up to scrutiny." {
		t.Fatalf("with_examples example = %q, want saved sentence", got)
	}
}

func TestCompactExpressionsDeduplicatesCanonicalExpressionsAndMeanings(t *testing.T) {
	phrases := []PhraseSummary{
		{
			Phrase: "The proposal stood up to scrutiny.",
			Headwords: []SummaryHeadword{{
				Text: "stood up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remained convincing under examination",
			}},
		},
		{
			Phrase: "The methodology stood up to scrutiny but fell short of expectations.",
			Headwords: []SummaryHeadword{
				{Text: "stood up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remained convincing under examination"},
				{Text: "fell short of expectations", Canonical: "fall short of expectations", Meaning: "did not meet the hoped-for standard"},
			},
		},
		{
			Phrase: "Her argument stands up to scrutiny.",
			Headwords: []SummaryHeadword{{
				Text: "stands up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "withstands detailed criticism",
			}},
		},
	}

	got := compactExpressions(phrases)
	if len(got) != 2 {
		t.Fatalf("compact expressions = %#v, want 2 unique expressions", got)
	}
	if got[0].Expression != "stand up to scrutiny" {
		t.Fatalf("first expression = %q, want newest-first canonical expression", got[0].Expression)
	}
	if len(got[0].Meanings) != 2 || got[0].Meanings[0] != "remained convincing under examination" || got[0].Meanings[1] != "withstands detailed criticism" {
		t.Fatalf("meanings = %#v, want two distinct meanings in first-seen order", got[0].Meanings)
	}
	if got[1].Expression != "fall short of expectations" || len(got[1].Meanings) != 1 {
		t.Fatalf("second expression = %#v", got[1])
	}
}

func TestListPhrasesDefaultsToCompactAndPreservesCounts(t *testing.T) {
	var requestedHeadword string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedHeadword = r.URL.Query().Get("headword")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"phrase":"The proposal stood up to scrutiny.","headwords":[{"text":"stood up to scrutiny","canonical":"stand up to scrutiny","meaning":"remained convincing"}]},
			{"phrase":"Her argument stands up to scrutiny.","headwords":[{"text":"stands up to scrutiny","canonical":"stand up to scrutiny","meaning":"withstands criticism"}]}
		]`))
	}))
	t.Cleanup(server.Close)

	req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
		"Authorization": []string{"Bearer test-token"},
	}}}
	_, output, err := listPhrasesHandler(newAPIClient(server.URL))(context.Background(), req, ListPhrasesInput{Headword: "scrutiny"})
	if err != nil {
		t.Fatal(err)
	}
	if requestedHeadword != "scrutiny" {
		t.Fatalf("headword query = %q, want scrutiny", requestedHeadword)
	}
	if output.Format != "compact" || output.EntryCount != 2 || output.UniqueExpressionCount != 1 {
		t.Fatalf("compact metadata = %#v", output)
	}
	if output.Expressions == nil || len(*output.Expressions) != 1 {
		t.Fatalf("compact expressions = %#v", output.Expressions)
	}
	if output.Phrases != nil {
		t.Fatalf("compact output unexpectedly included full phrases: %#v", output.Phrases)
	}
}

func TestListPhrasesFullPreservesExistingDetailedOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"phrase":"The proposal stood up to scrutiny.","headwords":[{"text":"stood up to scrutiny","canonical":"stand up to scrutiny","meaning":"remained convincing"}]}]`))
	}))
	t.Cleanup(server.Close)

	req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
		"Authorization": []string{"Bearer test-token"},
	}}}
	_, output, err := listPhrasesHandler(newAPIClient(server.URL))(context.Background(), req, ListPhrasesInput{Format: "full"})
	if err != nil {
		t.Fatal(err)
	}
	if output.Format != "full" || output.EntryCount != 1 || output.UniqueExpressionCount != 1 {
		t.Fatalf("full metadata = %#v", output)
	}
	if output.Phrases == nil || len(*output.Phrases) != 1 || (*output.Phrases)[0].Phrase != "The proposal stood up to scrutiny." {
		t.Fatalf("full phrases = %#v", output.Phrases)
	}
	if output.Expressions != nil {
		t.Fatalf("full output unexpectedly included compact expressions: %#v", output.Expressions)
	}
}

func TestListPhrasesRejectsUnknownFormat(t *testing.T) {
	_, _, err := listPhrasesHandler(nil)(context.Background(), nil, ListPhrasesInput{Format: "with_meanings"})
	if err == nil || !strings.Contains(err.Error(), "compact or full") {
		t.Fatalf("unknown format error = %v", err)
	}
}

func TestListPhrasesEmptyCollectionKeepsActiveArray(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(server.Close)

	req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
		"Authorization": []string{"Bearer test-token"},
	}}}
	handler := listPhrasesHandler(newAPIClient(server.URL))

	_, compact, err := handler(context.Background(), req, ListPhrasesInput{})
	if err != nil {
		t.Fatal(err)
	}
	compactJSON, err := json.Marshal(compact)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(compactJSON), `"expressions":[]`) || strings.Contains(string(compactJSON), `"phrases"`) {
		t.Fatalf("empty compact JSON = %s", compactJSON)
	}

	_, full, err := handler(context.Background(), req, ListPhrasesInput{Format: "full"})
	if err != nil {
		t.Fatal(err)
	}
	fullJSON, err := json.Marshal(full)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fullJSON), `"phrases":[]`) || strings.Contains(string(fullJSON), `"expressions"`) {
		t.Fatalf("empty full JSON = %s", fullJSON)
	}
}

func TestCompactExpressionsLargeCollectionIsComplete(t *testing.T) {
	phrases := make([]PhraseSummary, 471)
	for i := range phrases {
		canonical := fmt.Sprintf("expression %03d", i%379)
		phrases[i] = PhraseSummary{
			Phrase: fmt.Sprintf("Saved example %03d.", i),
			Headwords: []SummaryHeadword{{
				Text: canonical, Canonical: canonical, Meaning: "contextual meaning",
			}},
		}
	}

	got := compactExpressions(phrases)
	if len(got) != 379 {
		t.Fatalf("large compact collection returned %d expressions, want 379", len(got))
	}
	if got[0].Expression != "expression 000" || got[378].Expression != "expression 378" {
		t.Fatalf("large compact collection was truncated or reordered: first=%q last=%q", got[0].Expression, got[378].Expression)
	}
}

func TestServerInstructionsPrioritizeSaveIntent(t *testing.T) {
	firstWindow := serverInstructions
	if len(firstWindow) > 512 {
		firstWindow = firstWindow[:512]
	}

	for _, want := range []string{"call add_phrase", "do not ask again", "Never save from a request that only asks"} {
		if !strings.Contains(firstWindow, want) {
			t.Errorf("first 512 instruction characters do not contain %q", want)
		}
	}
}

func TestExplorationInstructionsRequireOneUsefulConnection(t *testing.T) {
	for name, instructions := range map[string]string{
		"server": serverInstructions,
		"tool":   explorePhraseInstructions,
	} {
		for _, want := range []string{
			`exactly one`,
			`third`,
			`One useful connection`,
			`confusable word`,
			`meaningful opposite or contrast`,
			`Never force`,
		} {
			if !strings.Contains(instructions, want) {
				t.Errorf("%s exploration instructions do not contain %q", name, want)
			}
		}
	}
}

func TestExplorationInstructionsAllowComparingBothHeadwords(t *testing.T) {
	for name, instructions := range map[string]string{
		"server": serverInstructions,
		"tool":   explorePhraseInstructions,
	} {
		for _, want := range []string{
			"original and connected expressions together in one sentence",
			"include both as",
			"when to use each",
		} {
			if !strings.Contains(instructions, want) {
				t.Errorf("%s exploration instructions do not contain %q", name, want)
			}
		}
	}
}

func TestExplorationInstructionsRequireCanonicalHeadwordsAcrossChoices(t *testing.T) {
	for _, want := range []string{
		`"unbeknownst to me" and "unbeknownst to the engineering team" both use the headword "unbeknownst to"`,
		`Reuse the exact same canonical headword set`,
	} {
		if !strings.Contains(explorePhraseInstructions, want) {
			t.Errorf("exploration instructions do not contain %q", want)
		}
	}
}

func TestExplorationInstructionsPersonalizeChoicesWithoutInventingUserFacts(t *testing.T) {
	for name, instructions := range map[string]string{
		"server": serverInstructions,
		"tool":   explorePhraseInstructions,
	} {
		instructions = strings.ToLower(instructions)
		for _, want := range []string{
			"choice 1",
			"choice 2",
			"choice 3",
			"user's life",
			"never invent personal facts",
			"only a word or expression",
		} {
			if !strings.Contains(instructions, want) {
				t.Errorf("%s exploration instructions do not contain %q", name, want)
			}
		}
	}
}

func TestRenderPhraseChoicesHandler(t *testing.T) {
	handler := renderPhraseChoicesHandler()
	choice := PhraseChoice{
		Label:       "Everyday example",
		Recommended: true,
		Phrase:      "The delay had a pernicious effect on morale.",
		Headwords:   []Headword{{Text: "pernicious", Canonical: "pernicious", Meaning: "test gloss"}},
		Note:        "Formal; often describes harm that develops gradually.",
	}
	secondChoice := PhraseChoice{
		Label:     "Original context",
		Phrase:    "The article described the pernicious effect of misinformation.",
		Headwords: []Headword{{Text: "pernicious", Canonical: "pernicious", Meaning: "test gloss"}},
	}
	connection := PhraseChoice{
		Label:  "A nuanced near-synonym",
		Phrase: "The policy seemed pernicious at first, but its insidious effects only became clear years later.",
		Headwords: []Headword{
			{Text: "pernicious", Canonical: "pernicious", Meaning: "harmful, especially gradually"},
			{Text: "insidious", Canonical: "insidious", Meaning: "harmful in a subtle or deceptive way"},
		},
		Note: "Use pernicious for something generally harmful, and insidious when emphasizing that the harm develops subtly or deceptively.",
	}
	choices := []PhraseChoice{choice, secondChoice, connection}

	result, output, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: choices})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || len(result.Content) != 1 {
		t.Fatalf("render result = %#v, want one text content item", result)
	}
	textContent, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("render content = %T, want *mcp.TextContent", result.Content[0])
	}
	for _, want := range []string{
		"nothing has been saved yet",
		"1. Recommended",
		choice.Phrase,
		"2. Original context",
		secondChoice.Phrase,
		"Headwords: pernicious",
		choice.Note,
		"3. " + connection.Label,
		connection.Phrase,
		"Headwords: insidious, pernicious",
		connection.Note,
		"choose option 1, 2, or 3 to save",
	} {
		if !strings.Contains(textContent.Text, want) {
			t.Errorf("render fallback does not contain %q:\n%s", want, textContent.Text)
		}
	}
	for _, sourceURL := range []string{"https://www.merriam-webster.com/dictionary/pernicious", "https://www.merriam-webster.com/dictionary/insidious"} {
		if strings.Contains(textContent.Text, sourceURL) {
			t.Errorf("render fallback exposes source_url %q", sourceURL)
		}
	}
	if len(output.Choices) != 3 || output.Choices[0].Phrase != choice.Phrase || output.Choices[2].Phrase != connection.Phrase {
		t.Fatalf("render output = %#v, want original choices", output)
	}

	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{}); err == nil {
		t.Fatal("empty choices did not return an error")
	}
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: choices[:2]}); err == nil {
		t.Fatal("two choices did not return an error")
	}
	secondRecommended := secondChoice
	secondRecommended.Recommended = true
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{choice, secondRecommended, connection}}); err == nil {
		t.Fatal("multiple recommended choices did not return an error")
	}
	invalidConnection := connection
	invalidConnection.Label = "One useful connection"
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{choice, secondChoice, invalidConnection}}); err == nil {
		t.Fatal("generic connection title did not return an error")
	}
	emptyConnection := connection
	emptyConnection.Note = " "
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{choice, secondChoice, emptyConnection}}); err == nil {
		t.Fatal("empty connection note did not return an error")
	}

	blankHeadword := choice
	blankHeadword.Headwords = []Headword{{Text: " ", Canonical: " ", Meaning: "test gloss"}}
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{blankHeadword, secondChoice, connection}}); err == nil || !strings.Contains(err.Error(), "require text, canonical, and meaning") {
		t.Fatalf("blank headword error = %v", err)
	}
	invalidSourceURL := choice
	invalidSourceURL.Headwords = []Headword{{Text: "pernicious", Canonical: "pernicious", Meaning: "harmful", SourceURL: "javascript:alert(1)"}}
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{invalidSourceURL, secondChoice, connection}}); err == nil || !strings.Contains(err.Error(), "source_url must be an absolute HTTP(S) URL") {
		t.Fatalf("unsafe source_url error = %v", err)
	}
	differentHeadword := secondChoice
	differentHeadword.Headwords = []Headword{{Text: "pernicious effect", Canonical: "pernicious effect", Meaning: "test gloss"}}
	if _, _, err := handler(context.Background(), nil, RenderPhraseChoicesInput{Choices: []PhraseChoice{choice, differentHeadword, connection}}); err == nil {
		t.Fatal("different headwords across the first two choices did not return an error")
	}
}

func TestRequireToolAuth(t *testing.T) {
	const protectedResourceMetadataURL = "https://mcp.example.com/.well-known/oauth-protected-resource"

	t.Run("missing token returns ChatGPT OAuth challenge", func(t *testing.T) {
		called := false
		next := func(context.Context, *mcp.CallToolRequest, ExplorePhraseInput) (*mcp.CallToolResult, ExplorePhraseOutput, error) {
			called = true
			return nil, ExplorePhraseOutput{Instructions: "should not run"}, nil
		}
		handler := requireToolAuth("explore_phrase", protectedResourceMetadataURL, next)

		result, _, err := handler(context.Background(), nil, ExplorePhraseInput{Phrase: "test"})
		if err != nil {
			t.Fatal(err)
		}
		if called {
			t.Fatal("authenticated handler ran without a token")
		}
		if result == nil || !result.IsError {
			t.Fatal("missing token did not return a tool error")
		}
		challenges, ok := result.Meta["mcp/www_authenticate"].([]string)
		if !ok || len(challenges) != 1 {
			t.Fatalf("mcp/www_authenticate = %#v, want one challenge", result.Meta["mcp/www_authenticate"])
		}
		for _, want := range []string{protectedResourceMetadataURL, `error="invalid_token"`, `error_description="Authentication required"`} {
			if !strings.Contains(challenges[0], want) {
				t.Errorf("challenge %q does not contain %q", challenges[0], want)
			}
		}
	})

	t.Run("present token calls authenticated handler", func(t *testing.T) {
		called := false
		next := func(context.Context, *mcp.CallToolRequest, ExplorePhraseInput) (*mcp.CallToolResult, ExplorePhraseOutput, error) {
			called = true
			return nil, ExplorePhraseOutput{Instructions: "ok"}, nil
		}
		handler := requireToolAuth("explore_phrase", protectedResourceMetadataURL, next)
		req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
			"Authorization": []string{"Bearer test-token"},
		}}}

		_, output, err := handler(context.Background(), req, ExplorePhraseInput{Phrase: "test"})
		if err != nil {
			t.Fatal(err)
		}
		if !called || output.Instructions != "ok" {
			t.Fatalf("authenticated handler result = %#v, called = %v", output, called)
		}
	})

	t.Run("backend auth rejection returns ChatGPT OAuth challenge", func(t *testing.T) {
		next := func(context.Context, *mcp.CallToolRequest, ExplorePhraseInput) (*mcp.CallToolResult, ExplorePhraseOutput, error) {
			return nil, ExplorePhraseOutput{}, &apiStatusError{StatusCode: http.StatusUnauthorized}
		}
		handler := requireToolAuth("list_phrases", protectedResourceMetadataURL, next)
		req := &mcp.CallToolRequest{Extra: &mcp.RequestExtra{Header: http.Header{
			"Authorization": []string{"Bearer expired-token"},
		}}}

		result, _, err := handler(context.Background(), req, ExplorePhraseInput{Phrase: "test"})
		if err != nil {
			t.Fatal(err)
		}
		if result == nil || !result.IsError {
			t.Fatal("backend auth rejection did not return a tool error")
		}
		challenges, ok := result.Meta["mcp/www_authenticate"].([]string)
		if !ok || len(challenges) != 1 || !strings.Contains(challenges[0], `error="invalid_token"`) {
			t.Fatalf("mcp/www_authenticate = %#v, want invalid_token challenge", result.Meta["mcp/www_authenticate"])
		}
	})
}

func TestChoicesAllowInflectionAndContextualMeaningDifferences(t *testing.T) {
	choices := []PhraseChoice{
		{Phrase: "It stood up to scrutiny.", Headwords: []Headword{{Text: "stood up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remained convincing"}}},
		{Phrase: "It must stand up to scrutiny.", Headwords: []Headword{{Text: "stand up to scrutiny", Canonical: "stand up to scrutiny", Meaning: "remain convincing under examination"}}},
		{Label: "A meaningful opposite or contrast", Phrase: "It fell apart.", Note: "A contrasting outcome.", Headwords: []Headword{{Text: "fell apart", Canonical: "fall apart", Meaning: "failed completely"}}},
	}
	_, out, err := renderPhraseChoicesHandler()(context.Background(), nil, RenderPhraseChoicesInput{Choices: choices})
	if err != nil || len(out.Choices) != 3 {
		t.Fatalf("choices: %v %v", out, err)
	}
	if out.Choices[0].Headwords[0].Text != "stood up to scrutiny" {
		t.Fatal("actual form was normalized away")
	}
}
