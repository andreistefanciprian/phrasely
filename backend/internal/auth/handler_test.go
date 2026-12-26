package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andreistefanciprian/phrasely/internal/db"
	"github.com/andreistefanciprian/phrasely/internal/email"
	"github.com/gorilla/mux"
)

const (
	testSecret   = "test-secret"
	testUserID   = "550e8400-e29b-41d4-a716-446655440001"
	testTokenID  = "550e8400-e29b-41d4-a716-446655440002"
	testTokenVal = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

// mockStore satisfies db.Store for auth tests.
// Only the auth methods are wired; phrase methods panic if called.
type mockStore struct {
	getMagicLinkToken     func(ctx context.Context, tokenDigest []byte) (*db.MagicLinkToken, error)
	consumeMagicLinkToken func(ctx context.Context, tokenID string) (*db.User, error)
	createMagicLinkToken  func(ctx context.Context, email string, tokenDigest []byte, expiresAt time.Time) (*db.MagicLinkToken, error)
}

func (m *mockStore) Close() {}

func (m *mockStore) ReviewerAccountExists(context.Context, string) (bool, error) {
	return false, nil
}
func (m *mockStore) CreateMagicLinkToken(ctx context.Context, email string, tokenDigest []byte, expiresAt time.Time) (*db.MagicLinkToken, error) {
	if m.createMagicLinkToken != nil {
		return m.createMagicLinkToken(ctx, email, tokenDigest, expiresAt)
	}
	panic("not expected in auth tests")
}
func (m *mockStore) GetMagicLinkToken(ctx context.Context, tokenDigest []byte) (*db.MagicLinkToken, error) {
	return m.getMagicLinkToken(ctx, tokenDigest)
}
func (m *mockStore) ConsumeMagicLinkToken(ctx context.Context, tokenID string) (*db.User, error) {
	return m.consumeMagicLinkToken(ctx, tokenID)
}
func (m *mockStore) CreatePhrase(_ context.Context, _ string, _ db.CreatePhraseRequest) (*db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) ListPhrases(_ context.Context, _ string, _ string) ([]db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) ListPhrasesSummary(_ context.Context, _ string, _ string) ([]db.PhraseSummary, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) GetRandomPhrases(_ context.Context, _ string, _ int) ([]db.PhraseSummary, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) GetPhrase(_ context.Context, _ string, _ string) (*db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) DeletePhrase(_ context.Context, _ string, _ string) error {
	panic("not expected in auth tests")
}
func (m *mockStore) UpdatePhrase(_ context.Context, _ string, _ string, _ db.UpdatePhraseRequest) (*db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) CreateOAuthClient(_ context.Context, _ []string) (*db.OAuthClient, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) GetOAuthClient(_ context.Context, _ string) (*db.OAuthClient, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) CreateAuthorizationCode(_ context.Context, _ db.CreateAuthCodeRequest) (*db.OAuthAuthorizationCode, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) ConsumeAuthorizationCode(_ context.Context, _, _ string) (*db.OAuthAuthorizationCode, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) CreateRefreshToken(_ context.Context, _ db.CreateRefreshTokenRequest) (*db.OAuthRefreshToken, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) ConsumeRefreshToken(_ context.Context, _, _ string) (*db.OAuthRefreshToken, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) RevokeRefreshTokens(_ context.Context, _, _ string) error {
	panic("not expected in auth tests")
}
func (m *mockStore) SetPhraseEmbedding(_ context.Context, _ string, _ []float32) error {
	panic("not expected in auth tests")
}
func (m *mockStore) ListPhrasesWithoutEmbedding(_ context.Context) ([]db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) SearchPhrasesBySimilarity(_ context.Context, _ string, _ []float32, _ int) ([]db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) GetRelatedPhrases(_ context.Context, _ string, _ string, _ float64, _ int) ([]db.Phrase, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) GetDigestPreferences(_ context.Context, _ string) (*db.DigestPreferences, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) UpsertDigestPreferences(_ context.Context, _ string, _ string) (*db.DigestPreferences, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) ListDigestRecipients(_ context.Context) ([]db.DigestRecipient, error) {
	panic("not expected in auth tests")
}
func (m *mockStore) MarkDigestSent(_ context.Context, _ string, _ time.Time) error {
	panic("not expected in auth tests")
}
func (m *mockStore) AddWaitlistSignup(_ context.Context, _, _ string) error {
	panic("not expected in auth tests")
}

// spySender records calls to SendMagicLink for assertions.
type spySender struct {
	called bool
	to     string
	link   string
	err    error // error to return
}

func (s *spySender) SendMagicLink(to, link string) error {
	s.called = true
	s.to = to
	s.link = link
	return s.err
}
func (s *spySender) SendPhraseDigest(_ string, _ []email.DigestPhrase) error { return nil }

func newTestServer(store db.Store) *httptest.Server {
	r := mux.NewRouter()
	NewHandler(store, "http://localhost:8080", testSecret, &email.LogSender{}, 15*time.Minute, 30*24*time.Hour).RegisterRoutes(r)
	return httptest.NewServer(r)
}

func validToken() *db.MagicLinkToken {
	return &db.MagicLinkToken{
		ID:        testTokenID,
		Email:     "user@example.com",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		UsedAt:    nil,
	}
}

func TestVerify_Success(t *testing.T) {
	tokenBytes, _ := base64.RawURLEncoding.DecodeString(testTokenVal)
	wantDigest := sha256.Sum256(tokenBytes)
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, digest []byte) (*db.MagicLinkToken, error) {
			if !bytes.Equal(digest, wantDigest[:]) {
				t.Fatalf("expected SHA-256 digest %x, got %x", wantDigest, digest)
			}
			return validToken(), nil
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) {
			return &db.User{ID: testUserID, Email: "user@example.com"}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=" + testTokenVal)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["token"] == "" {
		t.Error("expected a JWT token in response")
	}
	userID, err := ParseJWT(body["token"], []byte(testSecret))
	if err != nil {
		t.Fatalf("parse JWT: %v", err)
	}
	if userID != testUserID {
		t.Errorf("expected JWT for verified user %q, got %q", testUserID, userID)
	}
}

func TestVerify_TokenNotFound(t *testing.T) {
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			return nil, db.ErrNotFound
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) { panic("should not be called") },
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=" + testTokenVal)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestVerify_TokenAlreadyUsed(t *testing.T) {
	usedAt := time.Now().Add(-1 * time.Minute)
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			tok := validToken()
			tok.UsedAt = &usedAt
			return tok, nil
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) { panic("should not be called") },
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=" + testTokenVal)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestVerify_TokenExpired(t *testing.T) {
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			tok := validToken()
			tok.ExpiresAt = time.Now().Add(-1 * time.Minute)
			return tok, nil
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) { panic("should not be called") },
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=" + testTokenVal)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestVerify_InvalidToken(t *testing.T) {
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			panic("should not be called for malformed token")
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) { panic("should not be called") },
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=malformed")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestVerify_MissingToken(t *testing.T) {
	srv := newTestServer(&mockStore{})
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestVerify_RaceConditionAlreadyConsumed(t *testing.T) {
	// MarkTokenUsed returns ErrNotFound — simulates a concurrent request
	// consuming the token between our SELECT and UPDATE.
	store := &mockStore{
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			return validToken(), nil
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) {
			return nil, db.ErrNotFound
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/auth/verify?token=" + testTokenVal)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func newTestServerWithMailer(store db.Store, mailer email.Sender) *httptest.Server {
	r := mux.NewRouter()
	NewHandler(store, "http://localhost:8080", testSecret, mailer, 15*time.Minute, 30*24*time.Hour).RegisterRoutes(r)
	return httptest.NewServer(r)
}

func requestStore() *mockStore {
	return &mockStore{
		createMagicLinkToken: func(_ context.Context, _ string, _ []byte, _ time.Time) (*db.MagicLinkToken, error) {
			return validToken(), nil
		},
		getMagicLinkToken: func(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
			return validToken(), nil
		},
		consumeMagicLinkToken: func(_ context.Context, _ string) (*db.User, error) {
			return &db.User{ID: testUserID, Email: "user@example.com"}, nil
		},
	}
}

func TestRequest_CreatesPendingChallengeForEmail(t *testing.T) {
	store := requestStore()
	store.createMagicLinkToken = func(_ context.Context, email string, digest []byte, _ time.Time) (*db.MagicLinkToken, error) {
		if email != "user@example.com" {
			t.Fatalf("expected pending challenge for user@example.com, got %q", email)
		}
		if len(digest) != sha256.Size {
			t.Fatalf("expected %d-byte SHA-256 digest, got %d bytes", sha256.Size, len(digest))
		}
		return validToken(), nil
	}

	srv := newTestServerWithMailer(store, &spySender{})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/auth/request", "application/json",
		strings.NewReader(`{"email":"user@example.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRequest_MailerCalled(t *testing.T) {
	spy := &spySender{}
	store := requestStore()
	var storedDigest []byte
	store.createMagicLinkToken = func(_ context.Context, _ string, digest []byte, _ time.Time) (*db.MagicLinkToken, error) {
		storedDigest = append([]byte(nil), digest...)
		return validToken(), nil
	}
	srv := newTestServerWithMailer(store, spy)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/auth/request", "application/json",
		strings.NewReader(`{"email":"user@example.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !spy.called {
		t.Error("expected mailer.SendMagicLink to be called")
	}
	if spy.to != "user@example.com" {
		t.Errorf("expected to=user@example.com, got %q", spy.to)
	}
	rawToken := strings.TrimPrefix(spy.link, "http://localhost:8080/auth-verify?token=")
	tokenBytes, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(tokenBytes) != 32 {
		t.Fatalf("expected a URL-safe 32-byte raw token in magic link, got %q", rawToken)
	}
	wantDigest := sha256.Sum256(tokenBytes)
	if !bytes.Equal(storedDigest, wantDigest[:]) {
		t.Fatalf("stored value was not the SHA-256 digest of the emailed raw token")
	}
	if bytes.Equal(storedDigest, tokenBytes) {
		t.Fatal("raw token was passed to the store")
	}
}

func TestRequest_MailerErrorStillReturns200(t *testing.T) {
	// A mailer error should not block the user — handler still responds 200
	spy := &spySender{err: fmt.Errorf("smtp timeout")}
	srv := newTestServerWithMailer(requestStore(), spy)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/auth/request", "application/json",
		strings.NewReader(`{"email":"user@example.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 even on mailer error, got %d", resp.StatusCode)
	}
}

func TestRequest_MissingEmail(t *testing.T) {
	srv := newTestServer(&mockStore{})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/auth/request", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestRequest_RejectsSQLInjectionPayloadAsEmail(t *testing.T) {
	srv := newTestServer(&mockStore{})
	defer srv.Close()

	payload := `{"email":"AND (SELECT 1662 FROM(SELECT COUNT(*),CONCAT('fhychc',((SELECT (ELT(1662=1662,1)))),'bylhxu',FLOOR(RAND(0)*2))x FROM INFORMATION_SCHEMA.PLUGINS GROUP BY x)a)-- -"}`
	resp, err := http.Post(srv.URL+"/auth/request", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}
