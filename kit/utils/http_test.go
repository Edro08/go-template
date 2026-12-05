package utils

import (
	"net/http"
	"testing"
)

func TestSanitizeHeaders(t *testing.T) {
	t.Run("nil or empty headers returns empty map", func(t *testing.T) {
		if got := SanitizeHeaders(nil); len(got) != 0 {
			t.Fatalf("SanitizeHeaders(nil) = %v, want empty map", got)
		}
		if got := SanitizeHeaders(http.Header{}); len(got) != 0 {
			t.Fatalf("SanitizeHeaders(empty) = %v, want empty map", got)
		}
	})

	t.Run("redacts sensitive headers and preserves safe ones", func(t *testing.T) {
		in := http.Header{
			"Authorization":       {"Bearer secret-token"},
			"Proxy-Authorization": {"Basic c2VjcmV0"},
			"Cookie":              {"session=abc"},
			"Set-Cookie":          {"session=xyz; HttpOnly"},
			"X-Api-Key":           {"key-123"},
			"Content-Type":        {"application/json"},
			"Accept":              {"application/json", "text/plain"},
		}

		got := SanitizeHeaders(in)

		for _, key := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key"} {
			if got[key] != "[REDACTED]" {
				t.Errorf("got[%q] = %q, want [REDACTED]", key, got[key])
			}
		}
		if got["Content-Type"] != "application/json" {
			t.Errorf("got[Content-Type] = %q, want application/json", got["Content-Type"])
		}
		if got["Accept"] != "application/json, text/plain" {
			t.Errorf("got[Accept] = %q, want 'application/json, text/plain'", got["Accept"])
		}
		if in.Get("Authorization") != "Bearer secret-token" {
			t.Errorf("input header was mutated: %q", in.Get("Authorization"))
		}
	})
}
