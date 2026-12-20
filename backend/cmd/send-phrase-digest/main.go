// Command send-phrase-digest sends the Phrase Digest email to every user who
// is due for one. Intended to run as a daily Cloud Run Job triggered by Cloud Scheduler.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // embed IANA timezone database — scratch image has none

	"github.com/andreistefanciprian/phrasely/internal/db"
	"github.com/andreistefanciprian/phrasely/internal/email"
	"github.com/andreistefanciprian/phrasely/internal/phrasedigest"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(os.Getenv("LOG_LEVEL")),
	})))

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is not set")
		os.Exit(1)
	}
	baseURL, err := digestBaseURL(os.Getenv("BASE_URL"))
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := db.NewPostgresStore(ctx, dsn)
	if err != nil {
		slog.Error("could not connect to database", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	var mailer email.Sender
	resendKey := os.Getenv("RESEND_API_KEY")
	emailFrom := os.Getenv("EMAIL_FROM")
	if resendKey != "" && emailFrom != "" {
		mailer = email.NewResendSender(resendKey, emailFrom, baseURL)
	} else {
		mailer = &email.LogSender{}
		slog.Warn("RESEND_API_KEY or EMAIL_FROM not set — digest logged to stdout")
	}

	svc := phrasedigest.NewService(store, mailer)

	runCtx, runCancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer runCancel()

	if err := svc.SendDue(runCtx); err != nil {
		slog.Error("send phrase digest failed", "error", err)
		os.Exit(1)
	}
}

func digestBaseURL(raw string) (string, error) {
	if raw == "" {
		raw = "http://localhost:3000"
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("BASE_URL must be an HTTP(S) origin without credentials, path, query, or fragment")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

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
