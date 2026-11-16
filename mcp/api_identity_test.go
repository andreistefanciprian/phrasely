package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type identityTokenProviderFunc func(context.Context) (string, error)

func (f identityTokenProviderFunc) Token(ctx context.Context) (string, error) { return f(ctx) }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestAPIClientAddsWorkloadTokenWithoutReplacingUserToken(t *testing.T) {
	client := newAPIClient("http://api.internal.example.test")
	client.identityToken = identityTokenProviderFunc(func(context.Context) (string, error) { return "workload-token", nil })
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("Authorization"); got != "Bearer user-token" {
			t.Fatalf("Authorization = %q", got)
		}
		if got := req.Header.Get("X-Serverless-Authorization"); got != "Bearer workload-token" {
			t.Fatalf("X-Serverless-Authorization = %q", got)
		}
		return identityTestResponse(http.StatusOK, `[]`), nil
	})

	if _, err := client.ListPhrasesSummary("user-token", ""); err != nil {
		t.Fatal(err)
	}
}

func TestAPIClientWithoutAudienceDoesNotAddWorkloadToken(t *testing.T) {
	client := newAuthenticatedAPIClient("http://api.internal.example.test", "")
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("X-Serverless-Authorization"); got != "" {
			t.Fatalf("X-Serverless-Authorization = %q, want empty", got)
		}
		return identityTestResponse(http.StatusOK, `[]`), nil
	})

	if _, err := client.ListPhrasesSummary("user-token", ""); err != nil {
		t.Fatal(err)
	}
}

func TestOAuthProxyUsesWorkloadAuthentication(t *testing.T) {
	client := newAPIClient("http://api.internal.example.test")
	client.identityToken = identityTokenProviderFunc(func(context.Context) (string, error) { return "workload-token", nil })
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("X-Serverless-Authorization"); got != "Bearer workload-token" {
			t.Fatalf("X-Serverless-Authorization = %q", got)
		}
		if got := req.Header.Get("Authorization"); got != "" {
			t.Fatalf("Authorization = %q, want empty", got)
		}
		return identityTestResponse(http.StatusCreated, `{"client_id":"abc123"}`), nil
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"redirect_uris":["https://chatgpt.com/cb"]}`))
	request.Header.Set("Content-Type", "application/json")
	proxyToBackend(recorder, request, client, "/internal/oauth/register")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
}

func TestAPIClientDoesNotSendRequestWhenIdentityTokenFails(t *testing.T) {
	transportCalled := false
	client := newAPIClient("http://api.internal.example.test")
	client.identityToken = identityTokenProviderFunc(func(context.Context) (string, error) { return "", fmt.Errorf("metadata unavailable") })
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		transportCalled = true
		return identityTestResponse(http.StatusOK, `[]`), nil
	})

	_, err := client.ListPhrasesSummary("user-token", "")
	if err == nil || !strings.Contains(err.Error(), "get API identity token") {
		t.Fatalf("error = %v", err)
	}
	if transportCalled {
		t.Fatal("request was sent without a workload identity token")
	}
}

func TestMetadataIdentityTokenProviderCachesValidToken(t *testing.T) {
	token := identityTestToken(time.Now().Add(time.Hour))
	requests := 0
	var mu sync.Mutex
	provider := &metadataIdentityTokenProvider{
		audience: "https://api-service.run.app",
		http: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			requests++
			mu.Unlock()
			if got := req.Header.Get("Metadata-Flavor"); got != "Google" {
				t.Fatalf("Metadata-Flavor = %q", got)
			}
			if got := req.URL.Query().Get("audience"); got != "https://api-service.run.app" {
				t.Fatalf("audience = %q", got)
			}
			return identityTestResponse(http.StatusOK, token), nil
		})},
	}

	for range 2 {
		if _, err := provider.Token(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if requests != 1 {
		t.Fatalf("metadata requests = %d, want 1", requests)
	}
}

func identityTestResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func identityTestToken(expiry time.Time) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, expiry.Unix())))
	return "header." + payload + ".signature"
}
