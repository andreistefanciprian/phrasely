package main

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// config contains every environment-derived setting used by the API. Loading
// these values once keeps application construction independent from os.Getenv.
type config struct {
	databaseURL          string
	port                 string
	baseURL              string
	baseURLSet           bool
	jwtSecret            string
	reviewerUserID       string
	reviewerPasswordHash string

	magicLinkTTL        time.Duration
	jwtTTL              time.Duration
	oauthAccessTokenTTL time.Duration
	relatedMaxDistance  float64

	resendAPIKey string
	emailFrom    string
	openAIAPIKey string

	elevenLabsAPIKey  string
	elevenLabsVoiceID string
	elevenLabsModelID string
	r2Endpoint        string
	r2Bucket          string
	r2AccessKeyID     string
	r2SecretAccessKey string
}

func loadConfig() (config, error) {
	// BASE_URL is the frontend origin — magic links point here so the browser
	// lands on the frontend /auth-verify page, not the API's /auth/verify endpoint.
	configuredBaseURL, baseURLSet := os.LookupEnv("BASE_URL")
	cfg := config{
		databaseURL:          os.Getenv("DATABASE_URL"),
		port:                 stringEnv("PORT", "8080"),
		baseURL:              stringEnv("BASE_URL", "http://localhost:3000"),
		baseURLSet:           baseURLSet && configuredBaseURL != "",
		jwtSecret:            os.Getenv("JWT_SECRET"),
		reviewerUserID:       os.Getenv("REVIEWER_USER_ID"),
		reviewerPasswordHash: os.Getenv("REVIEWER_PASSWORD_HASH"),
		magicLinkTTL:         durationEnv("MAGIC_LINK_TTL", 15*time.Minute),
		jwtTTL:               durationEnv("JWT_TTL", 30*24*time.Hour),
		oauthAccessTokenTTL:  durationEnv("OAUTH_ACCESS_TOKEN_TTL", time.Hour),
		relatedMaxDistance:   floatEnv("RELATED_MAX_DISTANCE", 0.45),
		resendAPIKey:         os.Getenv("RESEND_API_KEY"),
		emailFrom:            os.Getenv("EMAIL_FROM"),
		openAIAPIKey:         os.Getenv("OPENAI_API_KEY"),
		elevenLabsAPIKey:     os.Getenv("ELEVENLABS_API_KEY"),
		elevenLabsVoiceID:    os.Getenv("ELEVENLABS_VOICE_ID"),
		elevenLabsModelID:    os.Getenv("ELEVENLABS_MODEL_ID"),
		r2Endpoint:           os.Getenv("R2_ENDPOINT"),
		r2Bucket:             os.Getenv("R2_BUCKET"),
		r2AccessKeyID:        os.Getenv("R2_ACCESS_KEY_ID"),
		r2SecretAccessKey:    os.Getenv("R2_SECRET_ACCESS_KEY"),
	}

	if cfg.databaseURL == "" {
		return config{}, fmt.Errorf("DATABASE_URL is not set")
	}
	if cfg.jwtSecret == "" {
		return config{}, fmt.Errorf("JWT_SECRET is not set")
	}
	baseURL, err := url.Parse(cfg.baseURL)
	if err != nil || (baseURL.Scheme != "http" && baseURL.Scheme != "https") || baseURL.Host == "" || baseURL.User != nil || (baseURL.Path != "" && baseURL.Path != "/") || baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return config{}, fmt.Errorf("BASE_URL must be an HTTP(S) origin without credentials, path, query, or fragment")
	}
	cfg.baseURL = baseURL.Scheme + "://" + baseURL.Host

	return cfg, nil
}

func stringEnv(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

// parseLogLevel maps a LOG_LEVEL string to a slog.Level.
// Defaults to INFO for empty or unrecognised values.
func parseLogLevel(s string) slog.Level {
	switch strings.ToUpper(s) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// floatEnv reads a float64 from the named env var, falling back to def if unset or invalid.
func floatEnv(key string, def float64) float64 {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		slog.Warn("invalid float env var, using default", "key", key, "value", val, "default", def)
		return def
	}
	return f
}

// durationEnv reads a duration from the named env var (e.g. "15m", "720h"),
// falling back to def if unset or invalid.
func durationEnv(key string, def time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		slog.Warn("invalid duration env var, using default", "key", key, "value", val, "default", def)
		return def
	}
	return d
}
