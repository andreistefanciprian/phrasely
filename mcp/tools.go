package main

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const explorePhraseInstructions = `You are an English vocabulary guide helping the user understand and remember a word, phrase, or expression they encountered in real life.

The user gives you a word, phrase, sentence, or fragment they encountered in a podcast, conversation, book, movie, article, social media post, or everyday speech. They may provide a real context or only the target expression.

Do this locally. Do not persist anything — saving is a separate step handled by add_phrase.

1. Understand.
	- Identify the likely target headword or fixed expression.
	- Use the canonical taught form: keep fixed particles or prepositions, but exclude the replaceable person, thing, or group that completes the construction. For example, "unbeknownst to me" and "unbeknownst to the engineering team" both use the headword "unbeknownst to".
	- Explain its meaning in the supplied context in simple English.
	- Explain useful nuance where relevant: tone, register, connotation, or difference from a similar word.
	- Treat idioms and fixed expressions as one headword.

2. Build choice 1 from the original context when one exists.
	- If the user supplied a concrete real-world context, flesh it out into a polished, natural choice 1: correct grammar and awkward wording without changing what the user meant.
	- Preserve the user's original meaning, subject matter, tone, and provenance. Never invent provenance.
	- If the source expresses an opinion, controversial claim, political argument, or religious argument, preserve it as the speaker's claim rather than silently converting it into an objective fact.
	- If the user supplied only a word or expression without a concrete context, make choice 1 a personalized context from the user's life instead.

3. Bring the expression into the user's life.
	- Make choice 2 a distinct, personalized context using the same headword or expression: something the user could realistically say or write in their own life.
	- Personalize from details actually known through the conversation and reliably available user context. Never invent personal facts. If little is known, use a broadly plausible first-person situation that does not claim unknown biographical details.
	- Make the personal contexts vivid, memorable, natural, and easy to understand. Avoid generic dictionary-style examples.
	- Preserve the exact expression where doing so is natural.
	- Keep choices 1 and 2 meaningfully different. When choice 1 is also personalized because no original context was supplied, use a different realistic situation for choice 2.
	- The purpose is active vocabulary acquisition: make the expression feel usable by this user, not merely understood.

4. Teach useful usage patterns.
	- When useful, teach the single most useful collocation or grammatical construction to remember, e.g. "conflate X with Y", "fret about/over", "pernicious effect/influence", "mete out punishment", "encroach on". Keep this concise.

5. Offer saveable choices without persisting.
	- Never call add_phrase from exploration alone. The user must click Save in the phrase-choice UI or give a direct conversational save instruction.
	- Explain the expression conversationally, but use render_phrase_choices as the primary presentation of the three save-ready cards. Do not expose database-ready JSON or dictionary URLs in prose.
	- After generating the first two choices, construct phrase, structured headwords, and note for each one using the add_phrase field rules. Reuse the exact same canonical headword set for these two choices; text and meaning must fit each sentence. Canonical equality groups grammatical variants, not necessarily identical senses. Never derive canonical forms by suffix stripping.
	- Add the useful connection from step 6 as the third choice, then call render_phrase_choices once with all three save-ready choices. Mark at most one best learning context as recommended. Avoid duplicating the full choices outside the UI.
	- If render_phrase_choices or interactive UI is unavailable, present and number the alternatives conversationally so the user can select one.
	- If the user instead gives a direct save instruction that clearly identifies a phrase, construct that entry and call add_phrase without rendering choices again.

6. Add one useful connection.
	- Include exactly one compact, save-ready teaching connection as choice 3 in render_phrase_choices; do not repeat it in conversational prose.
	- Choose the highest-value link for this expression, in this order: a likely confusable word; a meaningful opposite or contrast; a nuanced near-synonym; a register alternative; a common collocation or grammatical construction; a word-family link; a common learner mistake or meaning boundary; or, when none of those is genuinely useful, a memorable association.
	- Use the selected category as the card title. Never title the card "One useful connection".
	- Construct the connection's phrase, structured headwords, and note using the add_phrase field rules. Make the phrase a memorable example worth saving. When natural and useful, demonstrate the original and connected expressions together in one sentence and include both as structured headwords with sentence-specific meanings and source_url fields. Otherwise, use only the connected expression as the card's headword.
	- Ground the connection phrase in another realistic context from the user's life, following the same personalization and no-invention rules as choices 1 and 2.
	- Use the note to explain the relationship or difference and when to use each expression in one or two short sentences. A single connection may mention a tightly related pair, such as a confusable word and the true opposite, when that materially improves understanding.
	- Never force an unnatural opposite, invent a similarity, repeat the usage note, or turn the aside into a second lesson.`

// registerTools attaches the Vocabulary Buddy tools to the MCP server.
func registerTools(server *mcp.Server, api *apiClient, protectedResourceMetadataURL string) {
	// pFalse is a *bool pointing to false, used for pointer-typed ToolAnnotations fields.
	pFalse := new(bool)

	mcp.AddTool(server, &mcp.Tool{
		Meta:        oauthToolMeta(),
		Name:        "list_phrases",
		Title:       "List Vocabulary Buddy phrases",
		InputSchema: listPhrasesInputSchema(),
		Description: "By default, return the user's complete, deduplicated vocabulary with distinct contextual meanings in compact format, suitable for naturally reinforcing saved expressions during conversation. Use full for saved examples and structured headwords. Optionally filter either format by matching headword text.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: pFalse,
			IdempotentHint:  true,
			OpenWorldHint:   pFalse,
		},
	}, requireToolAuth("list_phrases", protectedResourceMetadataURL, listPhrasesHandler(api)))

	mcp.AddTool(server, &mcp.Tool{
		Meta:        oauthToolMeta(),
		Name:        "sample_phrases",
		Title:       "Sample Vocabulary Buddy phrases",
		Description: "Randomly select expressions from the user's Vocabulary Buddy collection. The default compact format returns each expression with its contextual meaning, making it suitable for naturally reinforcing saved vocabulary throughout a conversation. Set format to with_examples for review, quizzes, or speaking practice that benefits from the saved example sentences. Do not use when the user wants a complete or recent list.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: pFalse,
			IdempotentHint:  true,
			OpenWorldHint:   pFalse,
		},
	}, requireToolAuth("sample_phrases", protectedResourceMetadataURL, samplePhrasesHandler(api)))

	mcp.AddTool(server, &mcp.Tool{
		Meta:        noAuthToolMeta(),
		Name:        "explore_phrase",
		Title:       "Explore a phrase with Vocabulary Buddy",
		Description: `Explore a word, phrase, or expression the user encountered in real life. Use this when the user wants to understand an expression, refine the context in which they heard it, or build memorable examples they could realistically use in their own life. Return Vocabulary Buddy's learning instructions for the assistant to apply locally, including one concise high-value learning connection. This tool does not call OpenAI and does not persist data. Do not use it when the user has already chosen a finished phrase and simply asks to save it.`,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: pFalse,
			IdempotentHint:  true,
			OpenWorldHint:   pFalse,
		},
	}, explorePhraseHandler())

	mcp.AddTool(server, &mcp.Tool{
		Meta:        renderPhraseChoicesToolMeta(),
		Name:        "render_phrase_choices",
		Title:       "Show Vocabulary Buddy phrase choices",
		Description: `Render the final exploration created after explore_phrase as three interactive, save-ready Vocabulary Buddy cards. The first two choices are contexts for the target expression. The third is one compact learning connection and uses the selected connection category as its label, never "One useful connection". This tool only presents content; it never saves by itself. The user can save any card from the UI, or continue using conversational selection when UI is unavailable. Do not use this tool when the user already gave a direct, unambiguous save instruction.`,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: pFalse,
			IdempotentHint:  true,
			OpenWorldHint:   pFalse,
		},
	}, renderPhraseChoicesHandler())

	mcp.AddTool(server, &mcp.Tool{
		Meta:        oauthAppToolMeta(),
		Name:        "add_phrase",
		Title:       "Add a phrase with Vocabulary Buddy",
		Description: `Save one finished phrase entry with Vocabulary Buddy. Construct the phrase, structured headwords, and note locally first — see each field's description for the construction rules — then call this tool. There is no need to call explore_phrase first if the user already supplied or chose a clear phrase. A clear request such as "add it", "save it", "add this one", or "add that to Vocabulary Buddy" is already confirmation; do not ask again. Never call this tool for a request that only asks for an explanation, definition, or rewrite. Ask which phrase only if the reference is genuinely ambiguous and cannot be resolved from conversation context.`,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: pFalse,
			IdempotentHint:  false,
			OpenWorldHint:   pFalse,
		},
	}, requireToolAuth("add_phrase", protectedResourceMetadataURL, addPhraseHandler(api)))
}

// oauthToolMeta declares that every collection-backed tool requires OAuth. The
// connector currently grants one permission, so the scopes array is empty.
// ChatGPT reads securitySchemes from _meta for MCP SDK compatibility.
func oauthToolMeta() mcp.Meta {
	return mcp.Meta{
		"securitySchemes": []map[string]any{
			{"type": "oauth2", "scopes": []string{}},
		},
	}
}

// noAuthToolMeta marks tools that do not access user data and can run without
// an OAuth session.
func noAuthToolMeta() mcp.Meta {
	return mcp.Meta{
		"securitySchemes": []map[string]any{
			{"type": "noauth"},
		},
	}
}

// requireToolAuth protects collection-backed tools while leaving MCP discovery
// public. The backend performs cryptographic validation of the supplied token.
func requireToolAuth[In, Out any](toolName, protectedResourceMetadataURL string, next mcp.ToolHandlerFor[In, Out]) mcp.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		if requestBearer(req) == "" {
			return toolAuthChallenge[Out](toolName, protectedResourceMetadataURL, "missing_or_invalid_bearer")
		}

		result, out, err := next(ctx, req, in)
		if isAPIAuthError(err) {
			return toolAuthChallenge[Out](toolName, protectedResourceMetadataURL, "backend_rejected_bearer")
		}
		if err == nil {
			slog.Debug("mcp: authenticated tool call", "tool", toolName)
		}
		return result, out, err
	}
}

func toolAuthChallenge[Out any](toolName, protectedResourceMetadataURL, reason string) (*mcp.CallToolResult, Out, error) {
	slog.Info("mcp: tool authentication challenged", "tool", toolName, "reason", reason)
	var zero Out
	challenge := fmt.Sprintf(
		`Bearer resource_metadata="%s", error="invalid_token", error_description="Authentication required"`,
		protectedResourceMetadataURL,
	)
	return &mcp.CallToolResult{
		Meta: mcp.Meta{
			"mcp/www_authenticate": []string{challenge},
		},
		Content: []mcp.Content{
			&mcp.TextContent{Text: "Authentication required: access token missing or invalid."},
		},
		IsError: true,
	}, zero, nil
}

// requestBearer reads the current HTTP request rather than the initialization
// request, because ChatGPT can add its OAuth token later on the same MCP session.
func requestBearer(req *mcp.CallToolRequest) string {
	if req == nil || req.Extra == nil {
		return ""
	}
	return bearerToken(req.Extra.Header.Get("Authorization"))
}

// ExplorePhraseInput is the input schema for the explore_phrase tool.
type ExplorePhraseInput struct {
	Phrase string `json:"phrase" jsonschema:"raw phrase, expression, or context the user wants to explore"`
}

// ExplorePhraseOutput is the output schema for the explore_phrase tool.
type ExplorePhraseOutput struct {
	Instructions string `json:"instructions"`
	Phrase       string `json:"phrase,omitempty"`
}

func explorePhraseHandler() mcp.ToolHandlerFor[ExplorePhraseInput, ExplorePhraseOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in ExplorePhraseInput) (*mcp.CallToolResult, ExplorePhraseOutput, error) {
		slog.Debug("tool: explore_phrase", "phrase_len", len(in.Phrase))
		return nil, ExplorePhraseOutput{Instructions: explorePhraseInstructions, Phrase: in.Phrase}, nil
	}
}

// PhraseChoice is one complete candidate that the phrase-choice UI can pass
// directly to add_phrase when the user clicks Save.
type PhraseChoice struct {
	Label       string     `json:"label,omitempty" jsonschema:"Short card title. Label choice 1 Original context when the user supplied one, otherwise use a concise personal-context label. Give choice 2 a concise personal-context label. For choice 3, use the selected learning-connection category, such as A likely confusable word or A nuanced near-synonym; never use One useful connection."`
	Recommended bool       `json:"recommended,omitempty" jsonschema:"True for at most one especially memorable or useful choice."`
	Phrase      string     `json:"phrase" jsonschema:"Complete save-ready phrase following the add_phrase phrase field rules."`
	Headwords   []Headword `json:"headwords" jsonschema:"One or more structured expressions. Choices 1 and 2 share canonical forms; actual text and contextual meanings may differ. Choice 3 may include both the original and connected expressions when its sentence naturally demonstrates both."`
	Note        string     `json:"note,omitempty" jsonschema:"Save-ready usage note following the add_phrase note field rules. Choice 3 requires one or two short sentences explaining the relationship or difference and when to use each expression."`
}

// RenderPhraseChoicesInput is the input schema for render_phrase_choices.
type RenderPhraseChoicesInput struct {
	Choices []PhraseChoice `json:"choices" jsonschema:"Exactly three save-ready cards. Choice 1 refines the user's supplied context, or uses a personalized context when none was supplied. Choice 2 is a distinct context the user could realistically use in their own life. These first two choices must use identical canonical headword sets. Choice 3 is one personalized learning connection and may use the connected expression alone or both the original and connected expressions in one natural comparison sentence."`
}

// RenderPhraseChoicesOutput mirrors the render input as structured content for
// the embedded MCP Apps component.
type RenderPhraseChoicesOutput struct {
	Choices []PhraseChoice `json:"choices"`
}

func renderPhraseChoicesHandler() mcp.ToolHandlerFor[RenderPhraseChoicesInput, RenderPhraseChoicesOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in RenderPhraseChoicesInput) (*mcp.CallToolResult, RenderPhraseChoicesOutput, error) {
		if len(in.Choices) != 3 {
			return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("render_phrase_choices requires exactly 3 choices")
		}

		recommended := 0
		for i, choice := range in.Choices {
			if strings.TrimSpace(choice.Phrase) == "" {
				return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice %d requires a phrase", i+1)
			}
			if len(choice.Headwords) == 0 {
				return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice %d requires at least one headword", i+1)
			}
			for _, headword := range choice.Headwords {
				if strings.TrimSpace(headword.Text) == "" || strings.TrimSpace(headword.Canonical) == "" || strings.TrimSpace(headword.Meaning) == "" {
					return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice %d headwords require text, canonical, and meaning", i+1)
				}
				if !validSourceURL(headword.SourceURL) {
					return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice %d headword source_url must be an absolute HTTP(S) URL", i+1)
				}
			}

			if i == 1 && !slices.Equal(canonicalWords(choice.Headwords), canonicalWords(in.Choices[0].Headwords)) {
				return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice %d canonical headword set must match the first choice", i+1)
			}
			if i == 2 {
				if strings.TrimSpace(choice.Label) == "" || strings.EqualFold(strings.TrimSpace(choice.Label), "One useful connection") {
					return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice 3 requires a specific learning-connection label")
				}
				if strings.TrimSpace(choice.Note) == "" {
					return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("choice 3 requires a note explaining the learning connection")
				}
			}
			if choice.Recommended {
				recommended++
			}
		}
		if recommended > 1 {
			return nil, RenderPhraseChoicesOutput{}, fmt.Errorf("render_phrase_choices accepts at most one recommended choice")
		}

		slog.Debug("tool: render_phrase_choices", "choice_count", len(in.Choices))
		return &mcp.CallToolResult{Content: []mcp.Content{
			&mcp.TextContent{Text: phraseChoicesFallback(in.Choices)},
		}}, RenderPhraseChoicesOutput{Choices: in.Choices}, nil
	}
}

func phraseChoicesFallback(choices []PhraseChoice) string {
	var b strings.Builder
	b.WriteString("Phrase choices — nothing has been saved yet:")

	for i, choice := range choices {
		fmt.Fprintf(&b, "\n\n%d. ", i+1)
		if choice.Recommended {
			b.WriteString("Recommended — ")
		} else if choice.Label != "" {
			fmt.Fprintf(&b, "%s — ", choice.Label)
		}
		b.WriteString(choice.Phrase)
		fmt.Fprintf(&b, "\n   Headwords: %s", strings.Join(canonicalWords(choice.Headwords), ", "))
		for _, w := range choice.Headwords {
			fmt.Fprintf(&b, "\n   %s: %s", w.Text, w.Meaning)
		}
		if choice.Note != "" {
			fmt.Fprintf(&b, "\n   Note: %s", choice.Note)
		}
	}

	b.WriteString("\n\nThe user can choose option 1, 2, or 3 to save.")
	return b.String()
}

// SamplePhrasesInput is the input schema for the sample_phrases tool.
type SamplePhrasesInput struct {
	Count  int    `json:"count,omitempty" jsonschema:"number of phrases to sample (default 1, max 10)"`
	Format string `json:"format,omitempty" jsonschema:"output format: compact (default) returns expressions and contextual meanings without saved example sentences; with_examples also includes each saved example sentence"`
}

// SampledPhrase groups the expressions that were saved together. Example is
// populated only when the caller explicitly requests the with_examples format.
type SampledPhrase struct {
	Example     string              `json:"example,omitempty"`
	Expressions []SampledExpression `json:"expressions"`
}

// SampledExpression is the compact expression-to-meaning mapping returned to
// the model. Storage metadata and canonical grouping forms are intentionally
// excluded from sampling responses.
type SampledExpression struct {
	Expression string `json:"expression"`
	Meaning    string `json:"meaning"`
}

// SamplePhrasesOutput is the output schema for the sample_phrases tool.
type SamplePhrasesOutput struct {
	Phrases []SampledPhrase `json:"phrases"`
}

func samplePhrasesHandler(api *apiClient) mcp.ToolHandlerFor[SamplePhrasesInput, SamplePhrasesOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in SamplePhrasesInput) (*mcp.CallToolResult, SamplePhrasesOutput, error) {
		jwt := requestBearer(req)
		count := in.Count
		if count < 1 {
			count = 1
		}
		if count > 10 {
			count = 10
		}
		if in.Format != "" && in.Format != "compact" && in.Format != "with_examples" {
			return nil, SamplePhrasesOutput{}, fmt.Errorf("format must be compact or with_examples")
		}
		slog.Debug("tool: sample_phrases", "count", count)
		phrases, err := api.GetRandomPhrases(jwt, count)
		if err != nil {
			if !isAPIAuthError(err) {
				slog.Error("tool: sample_phrases failed", "error", err)
			}
			return nil, SamplePhrasesOutput{}, err
		}
		slog.Debug("tool: sample_phrases returned", "count", len(phrases))
		return nil, SamplePhrasesOutput{Phrases: samplePhraseOutput(phrases, in.Format == "with_examples")}, nil
	}
}

func samplePhraseOutput(phrases []PhraseSummary, includeExamples bool) []SampledPhrase {
	result := make([]SampledPhrase, 0, len(phrases))
	for _, phrase := range phrases {
		sampled := SampledPhrase{
			Expressions: make([]SampledExpression, 0, len(phrase.Headwords)),
		}
		if includeExamples {
			sampled.Example = phrase.Phrase
		}
		for _, headword := range phrase.Headwords {
			sampled.Expressions = append(sampled.Expressions, SampledExpression{
				Expression: headword.Text,
				Meaning:    headword.Meaning,
			})
		}
		result = append(result, sampled)
	}
	return result
}

// ListPhrasesInput is the input schema for the list_phrases tool.
type ListPhrasesInput struct {
	Headword string `json:"headword,omitempty" jsonschema:"filter phrases to those containing this headword"`
	Format   string `json:"format,omitempty" jsonschema:"output format: compact (default) returns deduplicated canonical expressions with distinct contextual meanings; full returns saved examples and structured headwords"`
}

// CompactExpression groups every distinct contextual meaning recorded for one
// canonical expression. Canonical expressions are ordered by their first
// appearance in the backend's newest-first phrase list.
type CompactExpression struct {
	Expression string   `json:"expression"`
	Meanings   []string `json:"meanings"`
}

// ListPhrasesOutput is the output schema for the list_phrases tool.
type ListPhrasesOutput struct {
	Format                string               `json:"format"`
	EntryCount            int                  `json:"entry_count"`
	UniqueExpressionCount int                  `json:"unique_expression_count"`
	Expressions           *[]CompactExpression `json:"expressions,omitempty"`
	Phrases               *[]PhraseSummary     `json:"phrases,omitempty"`
}

func listPhrasesHandler(api *apiClient) mcp.ToolHandlerFor[ListPhrasesInput, ListPhrasesOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in ListPhrasesInput) (*mcp.CallToolResult, ListPhrasesOutput, error) {
		format := in.Format
		if format == "" {
			format = "compact"
		}
		if format != "compact" && format != "full" {
			return nil, ListPhrasesOutput{}, fmt.Errorf("format must be compact or full")
		}

		jwt := requestBearer(req)
		slog.Debug("tool: list_phrases", "headword", in.Headword, "format", format)
		phrases, err := api.ListPhrasesSummary(jwt, in.Headword)
		if err != nil {
			if !isAPIAuthError(err) {
				slog.Error("tool: list_phrases failed", "error", err)
			}
			return nil, ListPhrasesOutput{}, err
		}
		expressions := compactExpressions(phrases)
		output := ListPhrasesOutput{
			Format:                format,
			EntryCount:            len(phrases),
			UniqueExpressionCount: len(expressions),
		}
		if format == "full" {
			output.Phrases = &phrases
		} else {
			output.Expressions = &expressions
		}

		slog.Debug("tool: list_phrases returned", "entry_count", len(phrases), "unique_expression_count", len(expressions), "format", format)
		return nil, output, nil
	}
}

func listPhrasesInputSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:                 "object",
		PropertyOrder:        []string{"headword", "format"},
		AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		Properties: map[string]*jsonschema.Schema{
			"headword": {
				Type:        "string",
				Description: "Filter phrases to those containing this headword.",
			},
			"format": {
				Type:        "string",
				Description: "Output format. compact is the default and returns deduplicated canonical expressions with distinct contextual meanings; full returns saved examples and structured headwords.",
				Enum:        []any{"compact", "full"},
			},
		},
	}
}

func compactExpressions(phrases []PhraseSummary) []CompactExpression {
	expressions := make([]CompactExpression, 0)
	indexes := make(map[string]int)
	meanings := make(map[string]map[string]struct{})

	for _, phrase := range phrases {
		for _, headword := range phrase.Headwords {
			expression := strings.TrimSpace(headword.Canonical)
			if expression == "" {
				continue
			}

			index, exists := indexes[expression]
			if !exists {
				index = len(expressions)
				indexes[expression] = index
				meanings[expression] = make(map[string]struct{})
				expressions = append(expressions, CompactExpression{
					Expression: expression,
					Meanings:   []string{},
				})
			}

			meaning := strings.TrimSpace(headword.Meaning)
			if meaning == "" {
				continue
			}
			if _, duplicate := meanings[expression][meaning]; duplicate {
				continue
			}
			meanings[expression][meaning] = struct{}{}
			expressions[index].Meanings = append(expressions[index].Meanings, meaning)
		}
	}

	return expressions
}

// AddPhraseInput is the input schema for the add_phrase tool.
type AddPhraseInput struct {
	Phrase    string     `json:"phrase" jsonschema:"Polished natural sentence without added inline definitions or Markdown. Preserve legitimate parenthetical sentence content. Meanings belong in headwords."`
	Headwords []Headword `json:"headwords" jsonschema:"One or more structured expressions. Choices 1 and 2 share canonical forms; actual text and contextual meanings may differ."`
	Note      string     `json:"note,omitempty" jsonschema:"1-3 concise sentences on usage, nuance, tone, register, collocations, or — when genuinely interesting and well established — the word or expression's origin. Do not repeat the phrase unnecessarily, speculate, or invent etymology."`
}

// AddPhraseOutput is the output schema for the add_phrase tool.
// Returns only phrase and headwords — the internal ID and other fields are omitted
// as they are not needed by the model and should not be exposed.
type AddPhraseOutput struct {
	Phrase PhraseSummary `json:"phrase"`
}

func addPhraseHandler(api *apiClient) mcp.ToolHandlerFor[AddPhraseInput, AddPhraseOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in AddPhraseInput) (*mcp.CallToolResult, AddPhraseOutput, error) {
		jwt := requestBearer(req)
		slog.Debug("tool: add_phrase", "headword_count", len(in.Headwords))
		phrase, err := api.AddPhrase(jwt, AddPhraseRequest{
			Phrase:    in.Phrase,
			Headwords: in.Headwords,
			Note:      in.Note,
		})
		if err != nil {
			if !isAPIAuthError(err) {
				slog.Error("tool: add_phrase failed", "error", err)
			}
			return nil, AddPhraseOutput{}, err
		}
		slog.Debug("tool: add_phrase saved")
		return nil, AddPhraseOutput{Phrase: PhraseSummary{
			Phrase:    phrase.Phrase,
			Headwords: phrase.Headwords,
		}}, nil
	}
}
