package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

type reviewerTestStore func(context.Context, string) (bool, error)

func (s reviewerTestStore) ReviewerAccountExists(ctx context.Context, userID string) (bool, error) {
	return s(ctx, userID)
}

func TestReviewerLogin(t *testing.T) {
	const userID = "b0592f55-5442-4583-8c43-a91dc32ed853"
	const secret = "test-jwt-signing-secret"
	const password = "reviewer-test-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, configID, password, hash string
		exists                         bool
		status                         int
	}{
		{"success after wrong password", userID, password, string(hash), true, http.StatusOK},
		{"missing reviewer account", userID, password, string(hash), false, http.StatusServiceUnavailable},
		{"invalid user ID", "bad-uuid", password, string(hash), true, http.StatusNotFound},
		{"invalid hash", userID, password, "not-a-hash", true, http.StatusNotFound},
		{"disabled", "", password, "", true, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := mux.NewRouter()
			store := reviewerTestStore(func(_ context.Context, gotID string) (bool, error) {
				if gotID != userID {
					t.Errorf("account lookup got %q, want %q", gotID, userID)
				}
				return tc.exists, nil
			})
			RegisterReviewerLogin(router, store, secret, tc.configID, tc.hash)
			request := func(password string) *httptest.ResponseRecorder {
				body, err := json.Marshal(map[string]string{"username": "reviewer", "password": password})
				if err != nil {
					t.Fatal(err)
				}
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, ReviewerLoginPath, strings.NewReader(string(body))))
				return w
			}
			if tc.status == http.StatusOK {
				if got := request("wrong password").Code; got != http.StatusUnauthorized {
					t.Fatalf("wrong password got %d, want 401", got)
				}
			}
			w := request(tc.password)
			if w.Code != tc.status {
				t.Fatalf("got %d, want %d", w.Code, tc.status)
			}
			if w.Code != http.StatusOK {
				return
			}
			var session struct {
				Token     string `json:"token"`
				ExpiresIn int    `json:"expires_in"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil {
				t.Fatal(err)
			}
			if id, err := ParseJWT(session.Token, []byte(secret)); err != nil || id != userID || session.ExpiresIn != 1800 {
				t.Fatalf("invalid reviewer session for %q, expires_in=%d, err=%v", id, session.ExpiresIn, err)
			}
		})
	}
}
