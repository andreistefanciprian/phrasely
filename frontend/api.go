package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// apiClient calls the private API on the internal network.
// The browser never talks to the API directly.
type apiClient struct {
	baseURL       string
	http          *http.Client
	audioHTTP     *http.Client
	identityToken identityTokenProvider
}

const audioProxyTimeout = 2*time.Minute + 10*time.Second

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

func newAPIClient(baseURL string) *apiClient {
	return &apiClient{
		baseURL:   baseURL,
		http:      &http.Client{Timeout: 10 * time.Second},
		audioHTTP: &http.Client{Timeout: audioProxyTimeout},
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

func (c *apiClient) do(req *http.Request, client *http.Client) (*http.Response, error) {
	if c.identityToken != nil {
		token, err := c.identityToken.Token(req.Context())
		if err != nil {
			return nil, fmt.Errorf("get API identity token: %w", err)
		}
		req.Header.Set("X-Serverless-Authorization", "Bearer "+token)
	}
	return client.Do(req)
}

// Proxy forwards a request to the API with the user's JWT and returns the raw response body + status.
func (c *apiClient) Proxy(method, path, jwt string, body io.Reader, contentType string) (int, []byte, error) {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.do(req, c.http)
	if err != nil {
		return 0, nil, fmt.Errorf("proxy request: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

// ProxyAudio starts an authenticated audio request and leaves the response body
// open for the caller to stream. Audio uses a separate, longer timeout because a
// cache miss may wait for speech generation and an R2 upload.
func (c *apiClient) ProxyAudio(ctx context.Context, path, jwt string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)

	resp, err := c.do(req, c.audioHTTP)
	if err != nil {
		return nil, fmt.Errorf("proxy audio request: %w", err)
	}
	return resp, nil
}

// RequestMagicLink asks the API to send a magic link to the given email.
func (c *apiClient) RequestMagicLink(email string) error {
	body := strings.NewReader(fmt.Sprintf(`{"email":%q}`, email))
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/auth/request", body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.do(req, c.http)
	if err != nil {
		return fmt.Errorf("request magic link: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned %d", resp.StatusCode)
	}
	return nil
}

// ListPhrases fetches all phrases for the authenticated user.
func (c *apiClient) ListPhrases(jwt string) ([]map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/v1/phrases", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	resp, err := c.do(req, c.http)
	if err != nil {
		return nil, fmt.Errorf("list phrases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned %d", resp.StatusCode)
	}
	var phrases []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&phrases); err != nil {
		return nil, fmt.Errorf("decode phrases: %w", err)
	}
	return phrases, nil
}

// ValidateOAuthClient checks with the backend that redirect_uri is registered
// for the given client_id. Returns an error if either is unknown or mismatched.
// Called on GET /authorize so we can show an error page (not a redirect) for
// bad params — per RFC 6749 §4.1.2.1 we must never redirect to an invalid URI.
func (c *apiClient) ValidateOAuthClient(clientID, redirectURI string) error {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/internal/oauth/clients/"+url.PathEscape(clientID), nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req, c.http)
	if err != nil {
		return fmt.Errorf("validate client: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("unknown client_id")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("backend returned %d", resp.StatusCode)
	}
	var client struct {
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	for _, u := range client.RedirectURIs {
		if u == redirectURI {
			return nil
		}
	}
	return fmt.Errorf("redirect_uri not registered for this client")
}

// IssueAuthCode calls the internal backend endpoint to create an OAuth 2.1
// authorization code. The backend validates client_id, resource, redirect_uri,
// and code_challenge, then stores a short-lived code and returns it.
// The user's JWT must be valid — the backend uses it to bind the code to the user.
func (c *apiClient) IssueAuthCode(jwt, clientID, resource, redirectURI, codeChallenge string) (string, error) {
	body := fmt.Sprintf(`{"client_id":%q,"resource":%q,"redirect_uri":%q,"code_challenge":%q}`,
		clientID, resource, redirectURI, codeChallenge)
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/internal/oauth/authorize",
		strings.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.do(req, c.http)
	if err != nil {
		return "", fmt.Errorf("issue auth code: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("backend returned %d", resp.StatusCode)
	}
	var result struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if result.Code == "" {
		return "", fmt.Errorf("empty code in response")
	}
	return result.Code, nil
}

// RevokeOAuthTokens revokes all active refresh tokens for the given client on behalf
// of the authenticated user. Called when the user denies an OAuth consent request so
// the client loses access even if it already holds tokens from a prior authorization.
// Errors are non-fatal — the caller should log and still redirect with error=access_denied.
func (c *apiClient) RevokeOAuthTokens(jwt, clientID string) error {
	slog.Debug("oauth: revoking tokens", "client_id", clientID)
	req, err := http.NewRequest(http.MethodDelete,
		c.baseURL+"/internal/oauth/tokens?client_id="+url.QueryEscape(clientID), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	resp, err := c.do(req, c.http)
	if err != nil {
		slog.Error("oauth: revoke: request failed", "client_id", clientID, "error", err)
		return fmt.Errorf("revoke oauth tokens: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		slog.Error("oauth: revoke: unexpected status", "client_id", clientID, "status", resp.StatusCode)
		return fmt.Errorf("backend returned %d", resp.StatusCode)
	}
	slog.Info("oauth: tokens revoked", "client_id", clientID)
	return nil
}

// VerifyToken exchanges a magic link token for a JWT.
func (c *apiClient) VerifyToken(token string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/auth/verify?token="+url.QueryEscape(token), nil)
	if err != nil {
		return "", fmt.Errorf("verify token request failed")
	}
	resp, err := c.do(req, c.http)
	if err != nil {
		// Transport errors include the full request URL, which contains the raw
		// magic-link token. Return a sanitized error because callers log it.
		return "", fmt.Errorf("verify token request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("invalid or expired link")
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if result.Token == "" {
		return "", fmt.Errorf("empty token in response")
	}
	return result.Token, nil
}
