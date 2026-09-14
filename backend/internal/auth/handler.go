package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/andreistefanciprian/phrasely/internal/db"
	"github.com/andreistefanciprian/phrasely/internal/email"
	"github.com/gorilla/mux"
)

type Handler struct {
	store        db.Store
	baseURL      string        // used to build the magic link; e.g. "http://localhost:3000"
	jwtSecret    []byte        // signs and verifies JWTs
	mailer       email.Sender  // sends magic link emails (ResendSender or LogSender)
	magicLinkTTL time.Duration // how long a magic link token is valid for
	jwtTTL       time.Duration // how long an issued JWT is valid for
}

func NewHandler(store db.Store, baseURL, jwtSecret string, mailer email.Sender, magicLinkTTL, jwtTTL time.Duration) *Handler {
	return &Handler{
		store:        store,
		baseURL:      baseURL,
		jwtSecret:    []byte(jwtSecret),
		mailer:       mailer,
		magicLinkTTL: magicLinkTTL,
		jwtTTL:       jwtTTL,
	}
}

func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/auth/request", h.request).Methods(http.MethodPost)
	r.HandleFunc("/auth/verify", h.verify).Methods(http.MethodGet)
}

type requestBody struct {
	Email string `json:"email"`
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)

// request handles POST /auth/request.
// It creates a pending email challenge without creating a user account.
func (h *Handler) request(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var body requestBody
	if err := dec.Decode(&body); err != nil {
		slog.Warn("reject auth request", "reason", "invalid_body", "remote_addr", r.RemoteAddr)
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	body.Email = strings.TrimSpace(body.Email)
	if !emailRe.MatchString(body.Email) {
		slog.Warn("reject auth request", "reason", "invalid_email", "remote_addr", r.RemoteAddr)
		respond(w, http.StatusBadRequest, map[string]string{"error": "a valid email is required"})
		return
	}

	rawToken, tokenDigest, err := newMagicLinkToken()
	if err != nil {
		slog.Error("generate magic link token", "error", err)
		respond(w, http.StatusInternalServerError, map[string]string{"error": "failed to process request"})
		return
	}

	_, err = h.store.CreateMagicLinkToken(r.Context(), body.Email, tokenDigest, time.Now().Add(h.magicLinkTTL))
	if err != nil {
		slog.Error("create magic link token", "error", err)
		respond(w, http.StatusInternalServerError, map[string]string{"error": "failed to process request"})
		return
	}

	// In production: send this link by email.
	// Locally: log it to stdout so you can click it directly from the terminal.
	// /auth-verify is the frontend page; it calls /auth/verify (API) internally.
	// Keeps the browser landing page separate from the API endpoint.
	link := h.baseURL + "/auth-verify?token=" + rawToken

	if err := h.mailer.SendMagicLink(body.Email, link); err != nil {
		// Log the error but not the link — the link contains the token and must not appear in production logs
		slog.Error("send magic link", "error", err, "email", body.Email)
	}

	slog.Debug("magic link sent", "email", body.Email)
	respond(w, http.StatusOK, map[string]string{"message": "magic link sent"})
}

// verify handles GET /auth/verify?token=<raw token>.
// It validates and consumes the token, creates/finds the verified user, and
// returns a signed JWT the client uses for all subsequent requests.
func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	rawToken := r.URL.Query().Get("token")
	if rawToken == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "token is required"})
		return
	}
	tokenBytes, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(tokenBytes) != 32 {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		return
	}
	tokenDigest := sha256.Sum256(tokenBytes)

	record, err := h.store.GetMagicLinkToken(r.Context(), tokenDigest[:])
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
			return
		}
		slog.Error("get magic link token", "error", err)
		respond(w, http.StatusInternalServerError, map[string]string{"error": "failed to verify token"})
		return
	}

	// Token must be unused and not expired
	if record.UsedAt != nil {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "token already used"})
		return
	}
	// !Before means >= — matches the DB's expires_at > NOW() so both agree on the boundary.
	if !time.Now().Before(record.ExpiresAt) {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "token expired"})
		return
	}

	// Atomically consume the token — guards against concurrent requests
	// claiming the same token. ErrNotFound means it was already used or
	// expired between our SELECT and this UPDATE.
	user, err := h.store.ConsumeMagicLinkToken(r.Context(), record.ID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			respond(w, http.StatusUnauthorized, map[string]string{"error": "token already used or expired"})
			return
		}
		slog.Error("mark token used", "error", err)
		respond(w, http.StatusInternalServerError, map[string]string{"error": "failed to verify token"})
		return
	}

	// Issue a signed JWT containing the user ID
	signed, err := SignJWT(user.ID, string(h.jwtSecret), h.jwtTTL)
	if err != nil {
		slog.Error("sign jwt", "error", err)
		respond(w, http.StatusInternalServerError, map[string]string{"error": "failed to issue token"})
		return
	}

	slog.Debug("jwt issued", "user_id", user.ID)
	respond(w, http.StatusOK, map[string]string{"token": signed})
}

func newMagicLinkToken() (string, []byte, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", nil, err
	}

	digest := sha256.Sum256(tokenBytes)
	return base64.RawURLEncoding.EncodeToString(tokenBytes), digest[:], nil
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
