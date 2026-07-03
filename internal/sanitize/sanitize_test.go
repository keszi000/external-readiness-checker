package sanitize

import (
	"net/http"
	"testing"
)

func TestURLMasksSensitiveQueryParameters(t *testing.T) {
	got := URL("https://example.com/path?address=Budapest&key=secret&token=value")

	if got != "https://example.com/path?address=Budapest&key=***&token=***" {
		t.Fatalf("unexpected masked URL: %s", got)
	}
}

func TestHeadersMaskSensitiveValues(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer secret")
	headers.Set("X-API-Key", "secret")
	headers.Set("User-Agent", "external-readiness-checker")

	masked := Headers(headers)
	if masked.Get("Authorization") != "***" {
		t.Fatalf("Authorization was not masked: %s", masked.Get("Authorization"))
	}
	if masked.Get("X-API-Key") != "***" {
		t.Fatalf("X-API-Key was not masked: %s", masked.Get("X-API-Key"))
	}
	if masked.Get("User-Agent") != "external-readiness-checker" {
		t.Fatalf("User-Agent should not be masked: %s", masked.Get("User-Agent"))
	}
}
