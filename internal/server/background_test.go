package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"urca/internal/background"
	"urca/internal/config"
)

type oneProject struct{ Projects }

func (oneProject) All() []config.Project { return []config.Project{{Name: "a", Path: "/a"}} }

func TestContext(t *testing.T) {
	access := testAccess()
	handler := New(access, nil, Catalog{Projects: oneProject{}, Backgrounds: background.NewStore(t.TempDir())}, fstest.MapFS{})
	signedIn := true
	expect := func(code int, method, path string, query url.Values, body string) string {
		t.Helper()
		r := httptest.NewRequest(method, "http://127.0.0.1:8080"+path+"?"+query.Encode(), strings.NewReader(body))
		r.Header.Set("Origin", "http://127.0.0.1:8080")
		if signedIn {
			r.AddCookie(access.newCookie(false))
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != code {
			t.Errorf("%s %s?%s: %d %s", method, path, query.Encode(), w.Code, w.Body)
		}
		return strings.TrimSpace(w.Body.String())
	}
	project := url.Values{"path": {"/a"}}
	file := url.Values{"path": {"/a"}, "name": {"a plan & more.txt"}}

	expect(204, "PUT", "/api/context", project, `{"instructions":"Use tabs."}`)
	expect(204, "PUT", "/api/context/file", file, "12345")
	if got := expect(200, "GET", "/api/context", project, ""); got != `{"instructions":"Use tabs.","files":[{"name":"a plan \u0026 more.txt","size":5}]}` {
		t.Error(got)
	}
	expect(409, "PUT", "/api/context/file", url.Values{"path": {"/a"}, "name": {"../x"}}, "x")
	expect(409, "PUT", "/api/context", project, `{"instructions":"`+strings.Repeat("x", 20_001)+`"}`)
	expect(http.StatusRequestEntityTooLarge, "PUT", "/api/context/file", file, strings.Repeat("x", maxReference+1))
	expect(204, "DELETE", "/api/context/file", file, "")
	if got := expect(200, "GET", "/api/context", project, ""); got != `{"instructions":"Use tabs.","files":[]}` {
		t.Error(got)
	}
	expect(400, "GET", "/api/context", url.Values{"path": {"/etc"}}, "")
	signedIn = false
	expect(401, "GET", "/api/context", project, "")
	expect(401, "PUT", "/api/context/file", file, "x")
}
