package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// apiClient calls the private backend API over the internal network,
// forwarding a caller-supplied JWT — mirrors frontend/api.go's pattern.
type apiClient struct {
	baseURL       string
	http          *http.Client
	identityToken identityTokenProvider
}

const cloudRunMetadataIdentityURL = "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity"

type identityTokenProvider interface {
	Token(context.Context) (string, error)
}

type metadataIdentityTokenProvider struct {
	audience string
	http     *http.Client

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

// apiStatusError preserves an unexpected backend status so tool wrappers can
// distinguish authentication failures from ordinary API errors.
type apiStatusError struct {
	StatusCode int
}

func (e *apiStatusError) Error() string {
	return fmt.Sprintf("API returned %d", e.StatusCode)
}

func isAPIAuthError(err error) bool {
	var statusErr *apiStatusError
	return errors.As(err, &statusErr) &&
		(statusErr.StatusCode == http.StatusUnauthorized || statusErr.StatusCode == http.StatusForbidden)
}

func newAPIClient(baseURL string) *apiClient {
	return &apiClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func newAuthenticatedAPIClient(baseURL, audience string) *apiClient {
	client := newAPIClient(baseURL)
	if audience != "" {
		client.identityToken = &metadataIdentityTokenProvider{
			audience: audience,
			http:     &http.Client{Timeout: 5 * time.Second},
		}
	}
	return client
}

func (p *metadataIdentityTokenProvider) Token(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.token != "" && time.Now().Add(5*time.Minute).Before(p.expiresAt) {
		return p.token, nil
	}

	endpoint, err := url.Parse(cloudRunMetadataIdentityURL)
	if err != nil {
		return "", fmt.Errorf("parse metadata identity URL: %w", err)
	}
	query := endpoint.Query()
	query.Set("audience", p.audience)
	query.Set("format", "full")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return "", fmt.Errorf("create identity token request: %w", err)
	}
	req.Header.Set("Metadata-Flavor", "Google")

	resp, err := p.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch identity token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch identity token: metadata server returned %d", resp.StatusCode)
	}

	tokenBytes, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		return "", fmt.Errorf("read identity token: %w", err)
	}
	token := strings.TrimSpace(string(tokenBytes))
	expiresAt, err := identityTokenExpiry(token)
	if err != nil {
		return "", err
	}

	p.token = token
	p.expiresAt = expiresAt
	return token, nil
}

func identityTokenExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("identity token has invalid JWT structure")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("decode identity token payload: %w", err)
	}
	var claims struct {
		ExpiresAt json.Number `json:"exp"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(payload)))
	decoder.UseNumber()
	if err := decoder.Decode(&claims); err != nil {
		return time.Time{}, fmt.Errorf("decode identity token claims: %w", err)
	}
	expiresUnix, err := strconv.ParseInt(claims.ExpiresAt.String(), 10, 64)
	if err != nil || expiresUnix <= 0 {
		return time.Time{}, fmt.Errorf("identity token has invalid expiry")
	}
	return time.Unix(expiresUnix, 0), nil
}

func (c *apiClient) do(req *http.Request) (*http.Response, error) {
	if c.identityToken != nil {
		token, err := c.identityToken.Token(req.Context())
		if err != nil {
			return nil, fmt.Errorf("get API identity token: %w", err)
		}
		req.Header.Set("X-Serverless-Authorization", "Bearer "+token)
	}
	return c.http.Do(req)
}

// PhraseSummary mirrors backend/internal/db.PhraseSummary — lightweight projection
// returned by GET /api/v1/phrases/summary to reduce token usage in AI contexts.
type PhraseSummary struct {
	Phrase    string            `json:"phrase"`
	Headwords []SummaryHeadword `json:"headwords"`
}

// SummaryHeadword is the model-facing projection of a stored headword.
// source_url is intentionally omitted because dictionary links are only needed
// while authoring and saving a phrase, not when listing saved phrases.
type SummaryHeadword struct {
	Text      string `json:"text"`
	Canonical string `json:"canonical"`
	Meaning   string `json:"meaning"`
}

// AddPhraseRequest holds the fields needed to create a new phrase, mirroring
// backend/internal/db.CreatePhraseRequest.
type AddPhraseRequest struct {
	Phrase    string     `json:"phrase"`
	Headwords []Headword `json:"headwords"`
	Note      string     `json:"note,omitempty"`
}

// AddPhrase creates a new phrase for the authenticated user.
func (c *apiClient) AddPhrase(jwt string, in AddPhraseRequest) (PhraseSummary, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return PhraseSummary{}, err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/phrases", bytes.NewReader(body))
	if err != nil {
		return PhraseSummary{}, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.do(req)
	if err != nil {
		return PhraseSummary{}, fmt.Errorf("add phrase: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return PhraseSummary{}, &apiStatusError{StatusCode: resp.StatusCode}
	}

	var phrase PhraseSummary
	if err := json.NewDecoder(resp.Body).Decode(&phrase); err != nil {
		return PhraseSummary{}, fmt.Errorf("decode phrase: %w", err)
	}
	return phrase, nil
}

// ListPhrasesSummary fetches a lightweight projection (phrase, headwords) of all
// phrases for the authenticated user. Used by the list_phrases MCP tool to minimise
// token usage — id and note are omitted.
func (c *apiClient) ListPhrasesSummary(jwt, headword string) ([]PhraseSummary, error) {
	reqURL := c.baseURL + "/api/v1/phrases/summary"
	if headword != "" {
		reqURL += "?headword=" + url.QueryEscape(headword)
	}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("list phrases summary: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &apiStatusError{StatusCode: resp.StatusCode}
	}

	var summaries []PhraseSummary
	if err := json.NewDecoder(resp.Body).Decode(&summaries); err != nil {
		return nil, fmt.Errorf("decode phrases summary: %w", err)
	}
	return summaries, nil
}

// GetRandomPhrases fetches count randomly selected phrases for the authenticated user.
func (c *apiClient) GetRandomPhrases(jwt string, count int) ([]PhraseSummary, error) {
	req, err := http.NewRequest(http.MethodGet,
		fmt.Sprintf("%s/api/v1/phrases/random?count=%d", c.baseURL, count), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)

	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("get random phrases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &apiStatusError{StatusCode: resp.StatusCode}
	}

	var summaries []PhraseSummary
	if err := json.NewDecoder(resp.Body).Decode(&summaries); err != nil {
		return nil, fmt.Errorf("decode random phrases: %w", err)
	}
	return summaries, nil
}
