package sanitize

import (
	"net/http"
	"net/url"
	"strings"
)

var sensitiveQueryKeys = map[string]struct{}{
	"key":           {},
	"api_key":       {},
	"apikey":        {},
	"token":         {},
	"access_token":  {},
	"client_secret": {},
	"password":      {},
	"secret":        {},
}

var sensitiveHeaderKeys = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
	"x-api-key":           {},
	"x-auth-token":        {},
}

func URL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	parsed.RawQuery = maskRawQuery(parsed.RawQuery)
	return parsed.String()
}

func Headers(headers http.Header) http.Header {
	masked := headers.Clone()
	for key := range masked {
		if _, sensitive := sensitiveHeaderKeys[strings.ToLower(key)]; sensitive {
			masked.Set(key, "***")
		}
	}
	return masked
}

func maskRawQuery(raw string) string {
	if raw == "" {
		return ""
	}

	parts := strings.Split(raw, "&")
	for i, part := range parts {
		key := part
		if before, _, found := strings.Cut(part, "="); found {
			key = before
		}

		decodedKey, err := url.QueryUnescape(key)
		if err != nil {
			decodedKey = key
		}
		if _, sensitive := sensitiveQueryKeys[strings.ToLower(decodedKey)]; !sensitive {
			continue
		}

		if strings.Contains(part, "=") {
			parts[i] = key + "=***"
		} else {
			parts[i] = key
		}
	}
	return strings.Join(parts, "&")
}
