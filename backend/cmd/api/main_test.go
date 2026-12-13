package main

import (
	"log/slog"
	"testing"

	"github.com/andreistefanciprian/phrasely/internal/email"
)

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input string
		want  slog.Level
	}{
		{"DEBUG", slog.LevelDebug},
		{"debug", slog.LevelDebug},
		{"INFO", slog.LevelInfo},
		{"WARN", slog.LevelWarn},
		{"WARNING", slog.LevelWarn},
		{"ERROR", slog.LevelError},
		{"", slog.LevelInfo},        // unset → INFO
		{"VERBOSE", slog.LevelInfo}, // unrecognised → INFO
	}
	for _, tt := range tests {
		if got := parseLogLevel(tt.input); got != tt.want {
			t.Errorf("parseLogLevel(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestNewMailerOnlyLogsMagicLinksForLocalDevelopment(t *testing.T) {
	tests := []struct {
		name        string
		baseURL     string
		baseURLSet  bool
		wantLogging bool
	}{
		{name: "explicit localhost", baseURL: "http://localhost:3000", baseURLSet: true, wantLogging: true},
		{name: "explicit loopback", baseURL: "http://127.0.0.1:3000", baseURLSet: true, wantLogging: true},
		{name: "default localhost", baseURL: "http://localhost:3000"},
		{name: "production", baseURL: "https://livingvocabulary.com"},
		{name: "invalid URL", baseURL: "://invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newMailer(config{baseURL: tt.baseURL, baseURLSet: tt.baseURLSet})
			_, logging := got.(*email.LogSender)
			if logging != tt.wantLogging {
				t.Fatalf("logging sender = %v, want %v (got %T)", logging, tt.wantLogging, got)
			}
			if !tt.wantLogging {
				if _, ok := got.(*email.DisabledSender); !ok {
					t.Fatalf("expected secret-safe disabled sender, got %T", got)
				}
			}
		})
	}
}
