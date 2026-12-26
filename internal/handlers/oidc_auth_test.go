package handlers

import (
	"testing"
)

func TestSafeRedirectPath(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", "/"},
		{"root", "/", "/"},
		{"simple path", "/anime/123", "/anime/123"},
		{"path with query", "/entry?id=1", "/entry?id=1"},
		{"protocol-relative", "//evil.example", "/"},
		{"absolute http", "http://evil.example", "/"},
		{"absolute https", "https://evil.example/x", "/"},
		{"scheme smuggling", "javascript:alert(1)", "/"},
		{"backslash smuggling", "/\\evil.example", "/"},
		{"relative path", "anime/123", "/"},
		{"api route", "/api/v1/auth/oidc/login", "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeRedirectPath(tt.input); got != tt.want {
				t.Errorf("safeRedirectPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
