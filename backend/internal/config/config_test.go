package config

import (
	"os"
	"testing"
)

func TestLoadRedirectDomain(t *testing.T) {
	tests := []struct {
		name       string
		value      *string // nil = unset
		production bool
		want       string
		wantErr    bool
	}{
		{"dev default when unset", nil, false, "localhost:8002", false},
		{"production requires it", nil, true, "", true},
		{"empty is rejected", ptr(""), false, "", true},
		{"blank is rejected", ptr("  "), true, "", true},
		{"host", ptr("s.example.com"), true, "s.example.com", false},
		{"host with port", ptr("localhost:8002"), false, "localhost:8002", false},
		{"trimmed", ptr(" s.example.com "), true, "s.example.com", false},
		{"scheme is rejected", ptr("https://s.example.com"), true, "", true},
		{"path is rejected", ptr("s.example.com/x"), true, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value == nil {
				t.Setenv("REDIRECT_DOMAIN", "") // registers restore on cleanup
				os.Unsetenv("REDIRECT_DOMAIN")
			} else {
				t.Setenv("REDIRECT_DOMAIN", *tt.value)
			}

			got, err := loadRedirectDomain(tt.production)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }
