package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"urca/internal/models"
)

func TestModels(t *testing.T) {
	access := testAccess()
	list := func(_ context.Context, id string) ([]models.Model, error) {
		return []models.Model{{ID: id + "/a", Name: "A", Efforts: []string{"low"}}, {ID: "b", Name: "B"}}, nil
	}
	handler := New(access, nil, Catalog{Models: list}, fstest.MapFS{})
	get := func(signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://127.0.0.1:8080/api/harnesses/pi/models", nil)
		if signedIn {
			r.AddCookie(access.newCookie(false))
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := get(true); strings.TrimSpace(w.Body.String()) != `[{"id":"pi/a","name":"A","efforts":["low"]},{"id":"b","name":"B","efforts":null}]` {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	if w := get(false); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
}
