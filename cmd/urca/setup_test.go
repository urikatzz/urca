package main

import "testing"

func TestParseIdentity(t *testing.T) {
	const format = `{"Self":{"DNSName":"mac.example.ts.net.","UserID":7},"User":{"7":{"LoginName":"`
	for name, want := range map[string]string{"me@example.com": "me@example.com", "mac.example.ts.net": ""} {
		login, origin := parseIdentity([]byte(format + name + `"}}}`))
		if login != want || origin != "https://mac.example.ts.net" {
			t.Errorf("%s: got %q %q", name, login, origin)
		}
	}
	if login, origin := parseIdentity([]byte(`{}`)); login != "" || origin != "" {
		t.Errorf("got %q %q without Tailscale", login, origin)
	}
}
