package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type identityTokenProviderFunc func(context.Context) (string, error)

func (f identityTokenProviderFunc) Token(ctx context.Context) (string, error) {
	return f(ctx)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAPIClientAddsWorkloadTokenWithoutReplacingUserToken(t *testing.T) {
	var gotAuthorization string
	var gotServerlessAuthorization string
	client := &apiClient{
		identityToken: identityTokenProviderFunc(func(context.Context) (string, error) {
			return "workload-token", nil
		}),
	}
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotAuthorization = req.Header.Get("Authorization")
		gotServerlessAuthorization = req.Header.Get("X-Serverless-Authorization")
		return response(http.StatusOK, "{}"), nil
	})}
	req, err := http.NewRequest(http.MethodGet, "http://api.internal.example.test/resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer user-token")

	resp, err := client.do(req, httpClient)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	resp.Body.Close()

	if gotAuthorization != "Bearer user-token" {
		t.Fatalf("Authorization = %q, want user token", gotAuthorization)
	}
	if gotServerlessAuthorization != "Bearer workload-token" {
		t.Fatalf("X-Serverless-Authorization = %q, want workload token", gotServerlessAuthorization)
	}
}

func TestAPIClientMethodsUseWorkloadAuthentication(t *testing.T) {
	newClient := func(t *testing.T) (*apiClient, *[]*http.Request) {
		t.Helper()
		requests := make([]*http.Request, 0, 1)
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			requests = append(requests, req.Clone(req.Context()))
			return response(http.StatusOK, `{}`), nil
		})
		client := newAPIClient("http://api.internal.example.test")
		client.http.Transport = transport
		client.audioHTTP.Transport = transport
		client.identityToken = identityTokenProviderFunc(func(context.Context) (string, error) {
			return "workload-token", nil
		})
		return client, &requests
	}
	assertHeaders := func(t *testing.T, requests []*http.Request, userToken string) {
		t.Helper()
		if len(requests) != 1 {
			t.Fatalf("requests = %d, want 1", len(requests))
		}
		if got := requests[0].Header.Get("X-Serverless-Authorization"); got != "Bearer workload-token" {
			t.Fatalf("X-Serverless-Authorization = %q", got)
		}
		if got := requests[0].Header.Get("Authorization"); got != userToken {
			t.Fatalf("Authorization = %q, want %q", got, userToken)
		}
	}

	t.Run("magic link", func(t *testing.T) {
		client, requests := newClient(t)
		if err := client.RequestMagicLink("learner@example.com"); err != nil {
			t.Fatalf("RequestMagicLink: %v", err)
		}
		assertHeaders(t, *requests, "")
	})

	t.Run("authenticated proxy", func(t *testing.T) {
		client, requests := newClient(t)
		if _, _, err := client.Proxy(http.MethodGet, "/api/v1/phrases", "user-token", nil, ""); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
		assertHeaders(t, *requests, "Bearer user-token")
	})

	t.Run("audio proxy", func(t *testing.T) {
		client, requests := newClient(t)
		resp, err := client.ProxyAudio(context.Background(), "/api/v1/phrases/id/audio", "user-token")
		if err != nil {
			t.Fatalf("ProxyAudio: %v", err)
		}
		resp.Body.Close()
		assertHeaders(t, *requests, "Bearer user-token")
	})
}

func TestAPIClientWithoutAudienceDoesNotAddWorkloadToken(t *testing.T) {
	client := newAuthenticatedAPIClient("http://api.internal.example.test", "")
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("X-Serverless-Authorization"); got != "" {
			t.Fatalf("X-Serverless-Authorization = %q, want empty", got)
		}
		return response(http.StatusOK, "{}"), nil
	})
	req, err := http.NewRequest(http.MethodGet, client.baseURL+"/resource", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.do(req, client.http)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	resp.Body.Close()
}

func TestAPIClientDoesNotSendRequestWhenIdentityTokenFails(t *testing.T) {
	transportCalled := false
	client := &apiClient{
		identityToken: identityTokenProviderFunc(func(context.Context) (string, error) {
			return "", errors.New("metadata unavailable")
		}),
	}
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		transportCalled = true
		return response(http.StatusOK, "{}"), nil
	})}
	req, err := http.NewRequest(http.MethodGet, "http://api.internal.example.test/resource", nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.do(req, httpClient)
	if err == nil || !strings.Contains(err.Error(), "get API identity token") {
		t.Fatalf("error = %v, want identity token error", err)
	}
	if transportCalled {
		t.Fatal("request was sent without a workload identity token")
	}
}

func TestMetadataIdentityTokenProviderCachesValidToken(t *testing.T) {
	token := testIdentityToken(time.Now().Add(time.Hour))
	requests := 0
	var mu sync.Mutex
	provider := &metadataIdentityTokenProvider{
		audience: "https://api-service.run.app",
		http: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			requests++
			mu.Unlock()
			if got := req.Header.Get("Metadata-Flavor"); got != "Google" {
				t.Fatalf("Metadata-Flavor = %q, want Google", got)
			}
			if got := req.URL.Query().Get("audience"); got != "https://api-service.run.app" {
				t.Fatalf("audience = %q", got)
			}
			return response(http.StatusOK, token), nil
		})},
	}

	for range 2 {
		got, err := provider.Token(context.Background())
		if err != nil {
			t.Fatalf("Token: %v", err)
		}
		if got != token {
			t.Fatalf("token = %q, want %q", got, token)
		}
	}
	if requests != 1 {
		t.Fatalf("metadata requests = %d, want 1", requests)
	}
}

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func testIdentityToken(expiresAt time.Time) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, expiresAt.Unix())))
	return header + "." + payload + ".signature"
}
