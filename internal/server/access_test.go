package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	testKey    = "0123456789012345678901234567890123456789"
	publicName = "mac.example.ts.net"
	owner      = "owner@example.com"
)

func testAccess() *Access { return NewAccess(testKey, owner, "https://"+publicName, "8080") }

func TestNetwork(t *testing.T) {
	const local = "127.0.0.1:8080"
	cases := []struct {
		name, method, host string
		headers            map[string]string
		want               int
	}{
		{"local page", "GET", local, nil, 200},
		{"rebound name", "GET", "evil.example:8080", nil, 403},
		{"owner over Tailscale", "GET", publicName, map[string]string{loginHeader: owner}, 200},
		{"someone else on the tailnet", "GET", publicName, map[string]string{loginHeader: "other@example.com"}, 403},
		{"public Funnel visitor", "GET", publicName, map[string]string{"X-Forwarded-For": "1.2.3.4"}, 403},
		{"proxied with a local host name", "GET", local, map[string]string{"X-Forwarded-For": "100.1.2.3"}, 403},
		{"post without origin", "POST", local, nil, 403},
		{"post from another site", "POST", local, map[string]string{"Origin": "https://evil.example"}, 403},
		{"post from the page", "POST", local, map[string]string{"Origin": "http://" + local}, 200},
		{"socket from another site", "GET", local, map[string]string{"Upgrade": "websocket", "Origin": "https://evil.example"}, 403},
		{"socket from the page", "GET", publicName,
			map[string]string{"Upgrade": "websocket", "Origin": "https://" + publicName, loginHeader: owner}, 200},
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(c.method, "/", nil)
			r.Host = c.host
			for k, v := range c.headers {
				r.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			testAccess().Network(ok).ServeHTTP(w, r)
			if w.Code != c.want {
				t.Fatalf("got %d, want %d", w.Code, c.want)
			}
		})
	}
}

func TestRemoteIsRefusedWithoutAConfiguredOwner(t *testing.T) {
	a := NewAccess(testKey, "", "https://"+publicName, "8080")
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = publicName
	w := httptest.NewRecorder()
	a.Network(http.NotFoundHandler()).ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("got %d", w.Code)
	}
}

func TestCookie(t *testing.T) {
	a := testAccess()
	value := a.newCookie(true).Value
	if !a.validCookie(value) {
		t.Fatal("fresh cookie refused")
	}
	for _, bad := range []string{"", "x", "9999999999.00", "9" + value} {
		if a.validCookie(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
	a.currentTime = func() time.Time { return time.Now().Add(cookieLife + time.Hour) }
	if a.validCookie(value) {
		t.Fatal("expired cookie accepted")
	}
}
