package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

const ReviewerLoginPath = "/internal/auth/reviewer"
const reviewerSessionTTL = 30 * time.Minute

type reviewerAccountStore interface {
	ReviewerAccountExists(context.Context, string) (bool, error)
}

// RegisterReviewerLogin enables the credential exchange only when a complete,
// valid reviewer configuration is present. Production API ingress requires IAM.
func RegisterReviewerLogin(r *mux.Router, store reviewerAccountStore, jwtSecret, userID, passwordHash string) {
	if userID == "" && passwordHash == "" {
		return
	}
	id, idErr := uuid.Parse(userID)
	hash := []byte(strings.TrimSpace(passwordHash))
	cost, hashErr := bcrypt.Cost(hash)
	if idErr != nil || id == uuid.Nil || hashErr != nil || cost < bcrypt.DefaultCost || cost > 14 {
		slog.Warn("reviewer sign-in disabled", "reason", "invalid configuration")
		return
	}

	// Bound concurrent bcrypt work per instance without delaying the next retry.
	checks := make(chan struct{}, 2)
	r.HandleFunc(ReviewerLoginPath, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		req.Body = http.MaxBytesReader(w, req.Body, 1024)
		var credentials struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(req.Body).Decode(&credentials); err != nil {
			respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
			return
		}
		if credentials.Username != "reviewer" || len(credentials.Password) == 0 || len(credentials.Password) > 72 {
			respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
			return
		}
		select {
		case checks <- struct{}{}:
		default:
			w.Header().Set("Retry-After", "1")
			respond(w, http.StatusTooManyRequests, map[string]string{"error": "try again shortly"})
			return
		}
		passwordErr := bcrypt.CompareHashAndPassword(hash, []byte(credentials.Password))
		<-checks
		if passwordErr != nil {
			respond(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
			return
		}
		exists, err := store.ReviewerAccountExists(req.Context(), id.String())
		if err != nil || !exists {
			slog.Warn("reviewer sign-in unavailable", "reason", "account lookup failed")
			respond(w, http.StatusServiceUnavailable, map[string]string{"error": "sign-in unavailable"})
			return
		}
		token, err := SignJWT(id.String(), jwtSecret, reviewerSessionTTL)
		if err != nil {
			respond(w, http.StatusServiceUnavailable, map[string]string{"error": "sign-in unavailable"})
			return
		}
		respond(w, http.StatusOK, map[string]any{"token": token, "expires_in": int(reviewerSessionTTL.Seconds())})
	}).Methods(http.MethodPost)
}
