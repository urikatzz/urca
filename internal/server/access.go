package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	cookieName  = "urca_session"
	cookieLife  = 30 * 24 * time.Hour
	loginHeader = "Tailscale-User-Login"
)

// Access decides who may talk to the server. A viewer controls a terminal, so
// every request must pass three independent checks: a known address, the
// owner's Tailscale identity when it came over the network, and the access key.
type Access struct {
	token       string
	owner       string
	publicHost  string
	origins     map[string]bool
	hosts       map[string]bool
	currentTime func() time.Time
	// isOwnAddress reports whether an IP address belongs to this Mac.
	isOwnAddress func(ip string) bool
}

// NewAccess builds the rules for a server on the local address.
func NewAccess(token, owner, publicOrigin, port string) *Access {
	a := &Access{token: token, owner: owner, origins: map[string]bool{}, hosts: map[string]bool{}, currentTime: time.Now, isOwnAddress: isOwnAddress}
	for _, host := range []string{"127.0.0.1:" + port, "localhost:" + port} {
		a.hosts[host] = true
		a.origins["http://"+host] = true
	}
	if u, err := url.Parse(publicOrigin); err == nil && u.Host != "" {
		a.publicHost = u.Host
		a.hosts[u.Host] = true
		a.origins[publicOrigin] = true
	}
	return a
}

// Network admits only the owner, on addresses Urca serves itself.
func (a *Access) Network(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.hosts[r.Host] { // Also defeats DNS rebinding.
			http.Error(w, "unknown address", http.StatusForbidden)
			return
		}
		if a.isRemote(r) && !a.isOwner(r) {
			http.Error(w, "this Urca belongs to someone else", http.StatusForbidden)
			return
		}
		if changesState(r) && !a.origins[r.Header.Get("Origin")] {
			http.Error(w, "request came from another site", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SignedIn admits only browsers that have presented the access key.
func (a *Access) SignedIn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || !a.validCookie(c.Value) {
			http.Error(w, "sign in first", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// AtMac admits only browsers on this Mac, for what opens a window on its screen.
func (a *Access) AtMac(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.isAtMac(r) {
			http.Error(w, "this can only be done on your Mac", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// isAtMac also recognizes a browser on this Mac that uses the Tailscale address.
// Tailscale Serve replaces the header, so a client cannot choose its value.
func (a *Access) isAtMac(r *http.Request) bool {
	return !a.isRemote(r) || a.isOwnAddress(r.Header.Get("X-Forwarded-For"))
}

func isOwnAddress(ip string) bool {
	wanted := net.ParseIP(ip)
	addresses, err := net.InterfaceAddrs()
	if wanted == nil || err != nil {
		return false
	}
	for _, address := range addresses {
		if own, ok := address.(*net.IPNet); ok && own.IP.Equal(wanted) {
			return true
		}
	}
	return false
}

func changesState(r *http.Request) bool {
	isSocket := strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
	return isSocket || (r.Method != http.MethodGet && r.Method != http.MethodHead)
}

// isRemote reports whether a proxy such as Tailscale Serve passed this on.
func (a *Access) isRemote(r *http.Request) bool {
	return r.Host == a.publicHost || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get(loginHeader) != ""
}

// isOwner trusts the header because Tailscale Serve removes any copy sent by a
// client. Public Funnel traffic has no such header and is refused.
func (a *Access) isOwner(r *http.Request) bool {
	return a.owner != "" && strings.EqualFold(r.Header.Get(loginHeader), a.owner)
}

func (a *Access) validKey(key string) bool {
	return subtle.ConstantTimeCompare([]byte(key), []byte(a.token)) == 1
}

func (a *Access) newCookie(secure bool) *http.Cookie {
	expires := a.currentTime().Add(cookieLife)
	stamp := strconv.FormatInt(expires.Unix(), 10)
	return &http.Cookie{
		Name: cookieName, Value: stamp + "." + a.sign(stamp), Path: "/", Expires: expires,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode,
	}
}

func (a *Access) validCookie(value string) bool {
	stamp, signature, ok := strings.Cut(value, ".")
	if !ok || !hmac.Equal([]byte(signature), []byte(a.sign(stamp))) {
		return false
	}
	expires, err := strconv.ParseInt(stamp, 10, 64)
	return err == nil && a.currentTime().Unix() < expires
}

func (a *Access) sign(stamp string) string {
	mac := hmac.New(sha256.New, []byte(a.token))
	mac.Write([]byte("urca cookie " + stamp))
	return hex.EncodeToString(mac.Sum(nil))
}
