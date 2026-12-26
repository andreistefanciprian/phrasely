package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

func reviewerOAuthNext(next string) string {
	parsed, err := url.Parse(next)
	if err != nil || !isSafeLocalRedirect(next) || !strings.HasPrefix(next, "/authorize?") || parsed.Path != "/authorize" || parsed.Fragment != "" {
		return ""
	}
	return next
}

func (app *application) reviewerLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Referrer-Policy", "no-referrer")
	next := reviewerOAuthNext(r.URL.Query().Get("next"))
	switch r.Method {
	case http.MethodGet:
		app.render(w, "reviewer-login.html", map[string]any{"Next": next})
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid sign-in request.", http.StatusBadRequest)
			return
		}
		next = reviewerOAuthNext(r.PostForm.Get("next"))
		session, status := app.api.reviewerSignIn(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"))
		if status != http.StatusOK {
			message := "Reviewer sign-in is unavailable."
			switch status {
			case http.StatusUnauthorized:
				message = "Invalid username or password."
			case http.StatusTooManyRequests:
				message = "Wait a moment, then try again."
				w.Header().Set("Retry-After", "1")
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			app.render(w, "reviewer-login.html", map[string]any{"Next": next, "Error": message})
			return
		}
		secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		http.SetCookie(w, &http.Cookie{
			Name: authCookieName, Value: session.Token, Path: "/", HttpOnly: true,
			Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: session.ExpiresIn,
		})
		http.SetCookie(w, &http.Cookie{
			Name: "oauth_next", Path: "/", HttpOnly: true, Secure: secure,
			SameSite: http.SameSiteLaxMode, MaxAge: -1,
		})
		if next == "" {
			next = "/bubble"
		}
		http.Redirect(w, r, next, http.StatusSeeOther)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type reviewerSession struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
}

func (c *apiClient) reviewerSignIn(ctx context.Context, username, password string) (reviewerSession, int) {
	var session reviewerSession
	payload, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return session, http.StatusServiceUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/auth/reviewer", bytes.NewReader(payload))
	if err != nil {
		return session, http.StatusServiceUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.do(req, c.http)
	if err != nil {
		return session, http.StatusServiceUnavailable
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusTooManyRequests:
		return session, resp.StatusCode
	case http.StatusOK:
		if json.NewDecoder(resp.Body).Decode(&session) == nil && session.Token != "" && session.ExpiresIn > 0 {
			return session, http.StatusOK
		}
	}
	return reviewerSession{}, http.StatusServiceUnavailable
}
