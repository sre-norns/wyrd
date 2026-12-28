package fakeidp

import (
	"net/url"
	"testing"
)

func TestLocalCallback(t *testing.T) {
	for raw, want := range map[string]bool{
		"http://localhost:8080/callback":      true,
		"http://127.0.0.1:4567/callback":      true,
		"https://[::1]/callback":              true,
		"https://example.org/callback":        false,
		"//localhost/callback":                false,
		"https://user@localhost/callback":     false,
		"https://localhost/callback#fragment": false,
	} {
		u, err := url.Parse(raw)
		if err != nil || localCallback(u) != want {
			t.Errorf("callback %q, want accepted=%t, parse error %v", raw, want, err)
		}
	}
}
