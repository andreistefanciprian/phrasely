package phrases

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andreistefanciprian/phrasely/internal/db"
	"github.com/andreistefanciprian/phrasely/internal/middleware"
	"github.com/gorilla/mux"
)

// testUserID is injected into every test request context so handlers
// receive a non-empty user ID and the mocks can assert it is passed through.
const testUserID = "550e8400-e29b-41d4-a716-446655440099"

// mockStore satisfies db.Store without a real database.
// Each test sets only the functions it needs; unset functions will panic if called.
type mockStore struct {
	createPhrase       func(ctx context.Context, userID string, req db.CreatePhraseRequest) (*db.Phrase, error)
	listPhrases        func(ctx context.Context, userID string, headword string) ([]db.Phrase, error)
	listPhrasesSummary func(ctx context.Context, userID string, headword string) ([]db.PhraseSummary, error)
	getRandomPhrases   func(ctx context.Context, userID string, count int) ([]db.PhraseSummary, error)
	getPhrase          func(ctx context.Context, userID string, id string) (*db.Phrase, error)
	getRelatedPhrases  func(ctx context.Context, userID string, phraseID string, maxDist float64, limit int) ([]db.Phrase, error)
	deletePhrase       func(ctx context.Context, userID string, id string) error
	updatePhrase       func(ctx context.Context, userID string, id string, req db.UpdatePhraseRequest) (*db.Phrase, error)
}

func (m *mockStore) Close() {}

func (m *mockStore) ReviewerAccountExists(context.Context, string) (bool, error) {
	return false, nil
}
func (m *mockStore) CreatePhrase(ctx context.Context, userID string, req db.CreatePhraseRequest) (*db.Phrase, error) {
	return m.createPhrase(ctx, userID, req)
}
func (m *mockStore) ListPhrases(ctx context.Context, userID string, headword string) ([]db.Phrase, error) {
	return m.listPhrases(ctx, userID, headword)
}
func (m *mockStore) ListPhrasesSummary(ctx context.Context, userID string, headword string) ([]db.PhraseSummary, error) {
	return m.listPhrasesSummary(ctx, userID, headword)
}
func (m *mockStore) GetRandomPhrases(ctx context.Context, userID string, count int) ([]db.PhraseSummary, error) {
	return m.getRandomPhrases(ctx, userID, count)
}
func (m *mockStore) GetPhrase(ctx context.Context, userID string, id string) (*db.Phrase, error) {
	return m.getPhrase(ctx, userID, id)
}
func (m *mockStore) DeletePhrase(ctx context.Context, userID string, id string) error {
	return m.deletePhrase(ctx, userID, id)
}
func (m *mockStore) UpdatePhrase(ctx context.Context, userID string, id string, req db.UpdatePhraseRequest) (*db.Phrase, error) {
	return m.updatePhrase(ctx, userID, id, req)
}

// Embedding methods — not exercised in phrase handler tests; panic if called.
func (m *mockStore) SetPhraseEmbedding(_ context.Context, _ string, _ []float32) error {
	panic("SetPhraseEmbedding not expected in phrase tests")
}
func (m *mockStore) ListPhrasesWithoutEmbedding(_ context.Context) ([]db.Phrase, error) {
	panic("ListPhrasesWithoutEmbedding not expected in phrase tests")
}
func (m *mockStore) SearchPhrasesBySimilarity(_ context.Context, _ string, _ []float32, _ int) ([]db.Phrase, error) {
	panic("SearchPhrasesBySimilarity not expected in phrase tests")
}
func (m *mockStore) GetRelatedPhrases(ctx context.Context, userID string, phraseID string, maxDist float64, limit int) ([]db.Phrase, error) {
	return m.getRelatedPhrases(ctx, userID, phraseID, maxDist, limit)
}

// Auth methods — not used in phrase tests; panic if called unexpectedly.
func (m *mockStore) CreateMagicLinkToken(_ context.Context, _ string, _ []byte, _ time.Time) (*db.MagicLinkToken, error) {
	panic("CreateMagicLinkToken not expected in phrase tests")
}
func (m *mockStore) GetMagicLinkToken(_ context.Context, _ []byte) (*db.MagicLinkToken, error) {
	panic("GetMagicLinkToken not expected in phrase tests")
}
func (m *mockStore) ConsumeMagicLinkToken(_ context.Context, _ string) (*db.User, error) {
	panic("ConsumeMagicLinkToken not expected in phrase tests")
}
func (m *mockStore) CreateOAuthClient(_ context.Context, _ []string) (*db.OAuthClient, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) GetOAuthClient(_ context.Context, _ string) (*db.OAuthClient, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) CreateAuthorizationCode(_ context.Context, _ db.CreateAuthCodeRequest) (*db.OAuthAuthorizationCode, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) ConsumeAuthorizationCode(_ context.Context, _, _ string) (*db.OAuthAuthorizationCode, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) CreateRefreshToken(_ context.Context, _ db.CreateRefreshTokenRequest) (*db.OAuthRefreshToken, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) ConsumeRefreshToken(_ context.Context, _, _ string) (*db.OAuthRefreshToken, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) RevokeRefreshTokens(_ context.Context, _, _ string) error {
	panic("not expected in phrase tests")
}
func (m *mockStore) GetDigestPreferences(_ context.Context, _ string) (*db.DigestPreferences, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) UpsertDigestPreferences(_ context.Context, _ string, _ string) (*db.DigestPreferences, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) ListDigestRecipients(_ context.Context) ([]db.DigestRecipient, error) {
	panic("not expected in phrase tests")
}
func (m *mockStore) MarkDigestSent(_ context.Context, _ string, _ time.Time) error {
	panic("not expected in phrase tests")
}
func (m *mockStore) AddWaitlistSignup(_ context.Context, _, _ string) error {
	panic("not expected in phrase tests")
}

// newTestServer wires a Handler with the given store and returns a test HTTP server.
// It injects testUserID into every request context so UserIDFromContext returns a
// non-empty value — exercising the actual scoping logic in each handler.
func newTestServer(store db.Store) *httptest.Server {
	r := mux.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), middleware.UserIDKey, testUserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	NewHandler(store, nil, 0.45).RegisterRoutes(r)
	return httptest.NewServer(r)
}

func TestListPhrases_ReturnsAll(t *testing.T) {
	store := &mockStore{
		listPhrases: func(_ context.Context, userID string, headword string) ([]db.Phrase, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			return []db.Phrase{
				{ID: "1", Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
				{ID: "2", Phrase: "A fortuitous meeting.", Headwords: []db.Headword{{Text: "fortuitous", Canonical: "fortuitous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 phrases, got %d", len(got))
	}
}

func TestListPhrases_EmptyReturnsArray(t *testing.T) {
	store := &mockStore{
		listPhrases: func(_ context.Context, userID string, _ string) ([]db.Phrase, error) {
			return []db.Phrase{}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	// Must return [] not null so the frontend can always iterate the response
	var got []db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got == nil {
		t.Error("expected empty array, got null")
	}
}

func TestListPhrases_HeadwordFilter(t *testing.T) {
	store := &mockStore{
		listPhrases: func(_ context.Context, userID string, headword string) ([]db.Phrase, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			if headword != "serendipitous" {
				t.Errorf("expected headword %q, got %q", "serendipitous", headword)
			}
			return []db.Phrase{
				{ID: "1", Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases?headword=serendipitous")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

const validUUID = "550e8400-e29b-41d4-a716-446655440000"

func TestRelatedPhrases_InvalidID(t *testing.T) {
	store := &mockStore{}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/not-a-uuid/related")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestRelatedPhrases_StoreFailure(t *testing.T) {
	store := &mockStore{
		getRelatedPhrases: func(_ context.Context, _ string, _ string, _ float64, _ int) ([]db.Phrase, error) {
			return nil, errors.New("database unavailable")
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/" + validUUID + "/related")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", resp.StatusCode)
	}
}

func TestRelatedPhrases_EmptyReturnsArray(t *testing.T) {
	store := &mockStore{
		getRelatedPhrases: func(_ context.Context, userID string, phraseID string, maxDist float64, limit int) ([]db.Phrase, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			if phraseID != validUUID {
				t.Errorf("expected phraseID %q, got %q", validUUID, phraseID)
			}
			if maxDist != 0.45 {
				t.Errorf("expected maxDist 0.45, got %v", maxDist)
			}
			if limit != 5 {
				t.Errorf("expected limit 5, got %d", limit)
			}
			return []db.Phrase{}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/" + validUUID + "/related")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got == nil {
		t.Error("expected empty array, got null")
	}
}

func TestRelatedPhrases_PopulatedResults(t *testing.T) {
	want := []db.Phrase{
		{ID: "550e8400-e29b-41d4-a716-446655440001", Phrase: "A fortuitous meeting.", Headwords: []db.Headword{{Text: "fortuitous", Canonical: "fortuitous", Meaning: "test gloss"}}},
		{ID: "550e8400-e29b-41d4-a716-446655440002", Phrase: "A happy accident.", Headwords: []db.Headword{{Text: "serendipity", Canonical: "serendipity", Meaning: "test gloss"}}},
	}
	store := &mockStore{
		getRelatedPhrases: func(_ context.Context, _ string, _ string, _ float64, _ int) ([]db.Phrase, error) {
			return want, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/" + validUUID + "/related")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d phrases, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].Phrase != want[i].Phrase {
			t.Errorf("unexpected phrase at index %d: %+v", i, got[i])
		}
	}
}

func TestGetPhrase_Success(t *testing.T) {
	store := &mockStore{
		getPhrase: func(_ context.Context, userID string, id string) (*db.Phrase, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			return &db.Phrase{ID: id, Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/" + validUUID)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != validUUID {
		t.Errorf("expected id %q, got %q", validUUID, got.ID)
	}
}

func TestGetPhrase_NotFound(t *testing.T) {
	store := &mockStore{
		getPhrase: func(_ context.Context, userID string, _ string) (*db.Phrase, error) {
			return nil, db.ErrNotFound
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/" + validUUID)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestGetPhrase_InvalidID(t *testing.T) {
	store := &mockStore{
		getPhrase: func(_ context.Context, userID string, _ string) (*db.Phrase, error) {
			t.Error("store should not be called for an invalid UUID")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/not-a-uuid")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUpdatePhraseRejectsLegacySourceURLs(t *testing.T) {
	r := mux.NewRouter()
	NewHandler(&mockStore{}, nil, 0.45).RegisterRoutes(r)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/phrases/550e8400-e29b-41d4-a716-446655440000", strings.NewReader(`{"source_urls":[]}`))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestUpdatePhrase_Success(t *testing.T) {
	updated := "updated note"
	store := &mockStore{
		updatePhrase: func(_ context.Context, userID string, _ string, req db.UpdatePhraseRequest) (*db.Phrase, error) {
			return &db.Phrase{ID: validUUID, Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}, Note: *req.Note}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	body := `{"note":"` + updated + `"}`
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/v1/phrases/"+validUUID, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Note != updated {
		t.Errorf("expected note %q, got %q", updated, got.Note)
	}
}

func TestUpdatePhrase_EmptyBody(t *testing.T) {
	store := &mockStore{
		updatePhrase: func(_ context.Context, userID string, _ string, _ db.UpdatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called when no fields provided")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/v1/phrases/"+validUUID, bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUpdatePhrase_EmptyFieldValues(t *testing.T) {
	store := &mockStore{
		updatePhrase: func(_ context.Context, userID string, _ string, _ db.UpdatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called when provided fields are empty strings")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	tests := []struct {
		name string
		body string
	}{
		{"empty phrase", `{"phrase":""}`},
		{"empty headwords", `{"headwords":[]}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/v1/phrases/"+validUUID, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestUpdatePhrase_NotFound(t *testing.T) {
	store := &mockStore{
		updatePhrase: func(_ context.Context, userID string, _ string, _ db.UpdatePhraseRequest) (*db.Phrase, error) {
			return nil, db.ErrNotFound
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/v1/phrases/"+validUUID, bytes.NewBufferString(`{"note":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestDeletePhrase_Success(t *testing.T) {
	store := &mockStore{
		deletePhrase: func(_ context.Context, userID string, _ string) error { return nil },
	}

	srv := newTestServer(store)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/phrases/"+validUUID, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204, got %d", resp.StatusCode)
	}
}

func TestDeletePhrase_NotFound(t *testing.T) {
	store := &mockStore{
		deletePhrase: func(_ context.Context, userID string, _ string) error { return db.ErrNotFound },
	}

	srv := newTestServer(store)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/phrases/"+validUUID, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestDeletePhrase_InvalidID(t *testing.T) {
	store := &mockStore{
		deletePhrase: func(_ context.Context, userID string, _ string) error {
			t.Error("store should not be called for an invalid UUID")
			return nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/phrases/not-a-uuid", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreatePhrase_Success(t *testing.T) {
	store := &mockStore{
		createPhrase: func(_ context.Context, userID string, req db.CreatePhraseRequest) (*db.Phrase, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			// Return a phrase that mirrors what Postgres would give back
			return &db.Phrase{
				ID:        "some-uuid",
				Phrase:    req.Phrase,
				Headwords: req.Headwords,
				Note:      req.Note,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	body := `{"phrase":"It was serendipitous.","headwords":[{"text": "serendipitous", "canonical": "serendipitous", "meaning": "test gloss"}],"note":"A happy accident."}`
	resp, err := http.Post(srv.URL+"/api/v1/phrases", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var got db.Phrase
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Headwords[0].Text != "serendipitous" {
		t.Errorf("expected headword %q, got %q", "serendipitous", got.Headwords[0])
	}
}

func TestCreatePhrase_MissingFields(t *testing.T) {
	// Store should never be called when validation fails
	store := &mockStore{
		createPhrase: func(_ context.Context, userID string, _ db.CreatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called on invalid input")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	tests := []struct {
		name string
		body string
	}{
		{"missing phrase", `{"headwords":[{"text": "serendipitous", "canonical": "serendipitous", "meaning": "test gloss"}]}`},
		{"missing headwords", `{"phrase":"It was serendipitous."}`},
		{"empty body", `{}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := http.Post(srv.URL+"/api/v1/phrases", "application/json", bytes.NewBufferString(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestCreatePhrase_InvalidJSON(t *testing.T) {
	store := &mockStore{
		createPhrase: func(_ context.Context, userID string, _ db.CreatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called on invalid JSON")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/v1/phrases", "application/json", bytes.NewBufferString(`not json`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreatePhrase_UnknownFields(t *testing.T) {
	store := &mockStore{
		createPhrase: func(_ context.Context, userID string, _ db.CreatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called when unknown fields are present")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	body := `{"phrase":"It was serendipitous.","headwords":[{"text": "serendipitous", "canonical": "serendipitous", "meaning": "test gloss"}],"unknown_field":"oops"}`
	resp, err := http.Post(srv.URL+"/api/v1/phrases", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreatePhrase_BodyTooLarge(t *testing.T) {
	store := &mockStore{
		createPhrase: func(_ context.Context, userID string, _ db.CreatePhraseRequest) (*db.Phrase, error) {
			t.Error("store should not be called when body exceeds size limit")
			return nil, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	// Build a payload larger than maxBodyBytes (1 KB)
	oversized := `{"phrase":"` + strings.Repeat("a", maxBodyBytes+1) + `","headwords":[{"text": "test", "canonical": "test", "meaning": "test gloss"}]}`
	resp, err := http.Post(srv.URL+"/api/v1/phrases", "application/json", bytes.NewBufferString(oversized))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestListPhrasesSummary_ReturnsLightweightProjection(t *testing.T) {
	store := &mockStore{
		listPhrasesSummary: func(_ context.Context, userID string, _ string) ([]db.PhraseSummary, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			return []db.PhraseSummary{
				{Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
				{Phrase: "A fortuitous meeting.", Headwords: []db.Headword{{Text: "fortuitous", Canonical: "fortuitous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/summary")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 summaries, got %d", len(got))
	}
	for i, item := range got {
		if len(item) != 2 || item["phrase"] == nil || item["headwords"] == nil {
			t.Fatalf("unexpected shape at index %d: %v", i, item)
		}
	}
}

func TestListPhrasesSummary_EmptyReturnsArray(t *testing.T) {
	store := &mockStore{
		listPhrasesSummary: func(_ context.Context, _ string, _ string) ([]db.PhraseSummary, error) {
			return []db.PhraseSummary{}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/summary")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got == nil {
		t.Error("expected empty array, got null")
	}
}

func TestListPhrasesSummary_ForwardsHeadwordFilter(t *testing.T) {
	store := &mockStore{
		listPhrasesSummary: func(_ context.Context, _ string, headword string) ([]db.PhraseSummary, error) {
			if headword != "serendipitous" {
				t.Errorf("expected headword %q, got %q", "serendipitous", headword)
			}
			return []db.PhraseSummary{
				{Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/summary?headword=serendipitous")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 filtered summary, got %d", len(got))
	}
}

func TestRandomPhrases_DefaultCount(t *testing.T) {
	store := &mockStore{
		getRandomPhrases: func(_ context.Context, userID string, count int) ([]db.PhraseSummary, error) {
			if userID != testUserID {
				t.Errorf("expected userID %q, got %q", testUserID, userID)
			}
			if count != 1 {
				t.Errorf("expected default count 1, got %d", count)
			}
			return []db.PhraseSummary{
				{Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/random")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 phrase, got %d", len(got))
	}
	for _, item := range got {
		if len(item) != 2 {
			t.Errorf("expected 2 keys per item (phrase, headwords), got %d: %v", len(item), item)
		}
	}
}

func TestRandomPhrases_ExplicitCount(t *testing.T) {
	store := &mockStore{
		getRandomPhrases: func(_ context.Context, _ string, count int) ([]db.PhraseSummary, error) {
			if count != 3 {
				t.Errorf("expected count 3, got %d", count)
			}
			return []db.PhraseSummary{
				{Phrase: "It was serendipitous.", Headwords: []db.Headword{{Text: "serendipitous", Canonical: "serendipitous", Meaning: "test gloss"}}},
				{Phrase: "A fortuitous meeting.", Headwords: []db.Headword{{Text: "fortuitous", Canonical: "fortuitous", Meaning: "test gloss"}}},
				{Phrase: "She was conspicuous.", Headwords: []db.Headword{{Text: "conspicuous", Canonical: "conspicuous", Meaning: "test gloss"}}},
			}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/random?count=3")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("expected 3 phrases, got %d", len(got))
	}
	for _, item := range got {
		if len(item) != 2 {
			t.Errorf("expected 2 keys per item (phrase, headwords), got %d: %v", len(item), item)
		}
	}
}

func TestRandomPhrases_CountCappedAt10(t *testing.T) {
	store := &mockStore{
		getRandomPhrases: func(_ context.Context, _ string, count int) ([]db.PhraseSummary, error) {
			if count != 10 {
				t.Errorf("expected count capped at 10, got %d", count)
			}
			return []db.PhraseSummary{}, nil
		},
	}

	srv := newTestServer(store)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/phrases/random?count=99")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got == nil {
		t.Error("expected empty array, got null")
	}
}

func TestStructuredHeadwordsValidationOnCreateAndPatch(t *testing.T) {
	for _, fragment := range []string{
		`[]`, `null`, `["legacy"]`,
		`[{"text":" ","canonical":"run","meaning":"move"}]`,
		`[{"text":"ran","meaning":"moved"}]`,
		`[{"text":"ran","canonical":"run"}]`,
		`[{"text":"ran","canonical":"run","meaning":"moved","source_url":"javascript:alert(1)"}]`,
	} {
		for _, method := range []string{http.MethodPost, http.MethodPatch} {
			t.Run(method+fragment, func(t *testing.T) {
				r := mux.NewRouter()
				NewHandler(&mockStore{}, nil, 0.45).RegisterRoutes(r)
				path := "/api/v1/phrases"
				body := `{"headwords":` + fragment + `}`
				if method == http.MethodPatch {
					path += "/" + validUUID
				} else {
					body = `{"phrase":"She ran.","headwords":` + fragment + `}`
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
				if w.Code != http.StatusBadRequest {
					t.Fatalf("status %d: %s", w.Code, w.Body.String())
				}
			})
		}
	}
}

func TestStructuredPatchReplacementAndNull(t *testing.T) {
	for _, fragment := range []string{`null`, `[{"text":"ran","canonical":"run","meaning":"moved quickly"},{"text":"home","canonical":"home","meaning":"to her residence","source_url":"https://example.com/home"}]`} {
		t.Run(fragment, func(t *testing.T) {
			called := false
			store := &mockStore{updatePhrase: func(_ context.Context, _ string, _ string, req db.UpdatePhraseRequest) (*db.Phrase, error) {
				called = true
				if fragment == "null" {
					if req.Headwords != nil {
						t.Fatal("null must leave unchanged")
					}
				} else if len(req.Headwords) != 2 || req.Headwords[0].SourceURL != "" || req.Headwords[1].SourceURL == "" {
					t.Fatalf("replacement: %+v", req.Headwords)
				}
				return &db.Phrase{Phrase: "She ran home (before dusk).", Headwords: req.Headwords}, nil
			}}
			r := mux.NewRouter()
			NewHandler(store, nil, 0.45).RegisterRoutes(r)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/api/v1/phrases/"+validUUID, strings.NewReader(`{"note":"","headwords":`+fragment+`}`)))
			if w.Code != http.StatusOK || !called {
				t.Fatalf("status %d %s", w.Code, w.Body.String())
			}
		})
	}
}
