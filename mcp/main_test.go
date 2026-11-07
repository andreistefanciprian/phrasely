package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHealthIncludesServerVersion(t *testing.T) {
	recorder := httptest.NewRecorder()

	handleHealth(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("X-Phrasely-Version"); got != serverVersion {
		t.Errorf("X-Phrasely-Version = %q, want %q", got, serverVersion)
	}
	if got := recorder.Body.String(); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
}
