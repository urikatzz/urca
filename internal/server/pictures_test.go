package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"urca/internal/pictures"
)

func TestAddPicture(t *testing.T) {
	access := testAccess()
	store := pictures.NewStore(t.TempDir())
	handler := New(access, nil, Catalog{Pictures: store}, fstest.MapFS{})
	send := func(body io.Reader, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/pictures", body)
		r.Header.Set("Origin", "http://127.0.0.1:8080")
		if signedIn {
			r.AddCookie(access.newCookie(false))
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	png := "\x89PNG\r\n\x1a\n"
	if w := send(strings.NewReader(png), false); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
	if w := send(strings.NewReader(png), true); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"picture-`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	if w := send(strings.NewReader("text"), true); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("text: %d", w.Code)
	}
	if w := send(strings.NewReader(png+strings.Repeat("x", maxPicture)), true); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("large: %d", w.Code)
	}
}
