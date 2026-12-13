package main

import "testing"

func TestDigestBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "default", want: "http://localhost:3000"},
		{name: "configured origin", raw: "https://vocabulary.example/", want: "https://vocabulary.example"},
		{name: "path rejected", raw: "https://vocabulary.example/app", wantErr: true},
		{name: "credentials rejected", raw: "https://user@vocabulary.example", wantErr: true},
		{name: "non HTTP scheme rejected", raw: "ftp://vocabulary.example", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := digestBaseURL(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("digestBaseURL(%q) = %q, want error", tt.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("digestBaseURL(%q) error = %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("digestBaseURL(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
