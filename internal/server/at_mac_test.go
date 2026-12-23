package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAtMac(t *testing.T) {
	const local, ownAddress = "127.0.0.1:8080", "100.64.0.1"
	cases := []struct {
		name, host, forwardedFor string
		want                     int
	}{
		{"local address", local, "", 200},
		{"this Mac over Tailscale", publicName, ownAddress, 200},
		{"phone", publicName, "100.64.0.2", 403},
		{"several proxies", publicName, ownAddress + ", 100.64.0.2", 403},
		{"unknown sender", publicName, "", 403},
	}
	a := testAccess()
	a.isOwnAddress = func(ip string) bool { return ip == ownAddress }
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", nil)
			r.Host = c.host
			if c.forwardedFor != "" {
				r.Header.Set("X-Forwarded-For", c.forwardedFor)
			}
			w := httptest.NewRecorder()
			a.AtMac(ok)(w, r)
			if w.Code != c.want {
				t.Fatalf("got %d, want %d", w.Code, c.want)
			}
		})
	}
}
