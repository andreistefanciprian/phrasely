package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestReviewerLoginErrors(t *testing.T) {
	for _, tc := range []struct {
		upstream, status int
		message, retry   string
	}{
		{401, 401, "Invalid username or password.", ""},
		{429, 429, "Wait a moment, then try again.", "1"},
		{404, 503, "Reviewer sign-in is unavailable.", ""},
	} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.upstream)
		}))
		app := &application{api: newAPIClient(upstream.URL)}
		req := httptest.NewRequest(http.MethodPost, "/reviewer-login", strings.NewReader("username=reviewer&password=test-password"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		app.reviewerLogin(w, req)
		upstream.Close()
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.message) || w.Header().Get("Retry-After") != tc.retry {
			t.Errorf("upstream status %d yielded %d, want %d with %q and Retry-After %q", tc.upstream, w.Code, tc.status, tc.message, tc.retry)
		}
		if got := w.Result().Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("upstream status %d yielded Content-Type %q", tc.upstream, got)
		}
	}
}

func TestReviewerLoginOAuthContinuation(t *testing.T) {
	const rawQuery = "state=example%2Bstate&code_challenge=example&client_id=example"
	const authorize = "/authorize?" + rawQuery
	const origin = "https://livingvocabulary.com"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/internal/auth/reviewer" {
			t.Errorf("unexpected credential exchange: %s %s", r.Method, r.URL.Path)
		}
		var credentials map[string]string
		if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil || credentials["username"] != "reviewer" || credentials["password"] != "test-password" {
			t.Error("upstream did not receive test credentials")
		}
		w.Write([]byte(`{"token":"session","expires_in":1800}`))
	}))
	defer upstream.Close()
	app := &application{api: newAPIClient(upstream.URL), reviewerLoginEnabled: true}
	router := http.NewServeMux()
	router.HandleFunc("/authorize", app.authorizePage)
	router.HandleFunc("/login", app.loginPage)
	router.Handle("/reviewer-login", http.NewCrossOriginProtection().Handler(http.HandlerFunc(app.reviewerLogin)))

	authPage := httptest.NewRecorder()
	router.ServeHTTP(authPage, httptest.NewRequest(http.MethodGet, origin+authorize, nil))
	loginURL := authPage.Header().Get("Location")
	if authPage.Code != http.StatusSeeOther || !strings.HasPrefix(loginURL, "/login?") {
		t.Fatalf("authorize did not redirect to login: %d %q", authPage.Code, loginURL)
	}
	loginPage := httptest.NewRecorder()
	router.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, origin+loginURL, nil))
	reviewerURL := "/reviewer-login?next=" + url.QueryEscape(authorize)
	if !strings.Contains(loginPage.Body.String(), reviewerURL) {
		t.Fatal("login page missing linked reviewer OAuth continuation")
	}
	reviewerPage := httptest.NewRecorder()
	router.ServeHTTP(reviewerPage, httptest.NewRequest(http.MethodGet, origin+reviewerURL, nil))
	if reviewerPage.Code != http.StatusOK || !strings.Contains(reviewerPage.Body.String(), "state=example%2Bstate&amp;code_challenge=example") {
		t.Fatal("reviewer form did not preserve OAuth request")
	}
	for _, tc := range []struct {
		origin, next, location string
		status                 int
	}{
		{origin, authorize, authorize, http.StatusSeeOther},
		{origin, "//example.com/authorize?state=test", "/bubble", http.StatusSeeOther},
		{"https://example.com", authorize, "", http.StatusForbidden},
	} {
		form := url.Values{"username": {"reviewer"}, "password": {"test-password"}, "next": {tc.next}}
		request := httptest.NewRequest(http.MethodPost, origin+"/reviewer-login", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Origin", tc.origin)
		result := httptest.NewRecorder()
		router.ServeHTTP(result, request)
		if result.Code != tc.status || result.Header().Get("Location") != tc.location {
			t.Errorf("got %d %q, want %d %q", result.Code, result.Header().Get("Location"), tc.status, tc.location)
		}
		if tc.status != http.StatusSeeOther {
			continue
		}
		cookies := result.Result().Cookies()
		if len(cookies) == 0 || cookies[0].Name != authCookieName || cookies[0].Value != "session" || cookies[0].MaxAge != 1800 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Error("reviewer auth cookie missing or invalid")
		}
	}
}
