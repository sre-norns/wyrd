package fakeidp

import (
	"net/url"
	"testing"
)

func TestLocalCallback(t *testing.T) {
	for raw, want := range map[string]string{
		"http://localhost:65536/callback":     "",
		"https://localhost:9000/callback?a=b": "https://localhost:9000/callback",
		"http://localhost:8080/callback":      "http://localhost:8080/callback",
		"http://127.0.0.1:4567/callback":      "http://127.0.0.1:4567/callback",
		"https://[::1]/callback":              "https://[::1]/callback",
		"https://example.org/callback":        "",
		"//localhost/callback":                "",
		"https://user@localhost/callback":     "",
		"https://localhost/callback#fragment": "",
	} {
		u, err := url.Parse(raw)
		if err != nil || localCallback(u) != want {
			t.Errorf("callback %q, want %q, parse error %v", raw, want, err)
		}
	}
}
