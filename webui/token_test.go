package webui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccessToken(t *testing.T) {
	old := Port
	Port = 8080
	defer func() { Port = old }()
	get := func(h http.Handler, path, token string) int {
		r := httptest.NewRequest("GET", "http://127.0.0.1:8080"+path, nil)
		r.Header.Set("X-JW-Study", "1")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "jw_token", Value: token})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	t.Setenv("JW_TOKEN", "segredo")
	h := handler()
	for _, path := range []string{"/", "/api/ping"} {
		for _, token := range []string{"", "errado", "segredo2"} {
			if code := get(h, path, token); code != http.StatusForbidden {
				t.Errorf("%s com token %q: %d", path, token, code)
			}
		}
		if code := get(h, path, "segredo"); code != http.StatusOK {
			t.Errorf("%s com token correto: %d", path, code)
		}
	}
	if code := get(h, "/api/db/get/lang", ""); code != http.StatusForbidden {
		t.Errorf("anotações sem token: %d", code)
	}

	t.Setenv("JW_TOKEN", "")
	if code := get(handler(), "/api/ping", ""); code != http.StatusOK {
		t.Errorf("sem JW_TOKEN configurado: %d", code)
	}
}
