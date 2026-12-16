package webui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dorianjunior/jwapi/helpers"
)

func TestLocalAPI(t *testing.T) {
	Port = 8080
	if err := helpers.DBInit(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer helpers.DBClose()
	h := handler()
	for _, tc := range []struct {
		method, path, host, origin, value string
		header                            bool
		want                              int
	}{
		{"GET", "/api/db/get/lang", "evil.test:8080", "", "", true, 403},
		{"GET", "/api/db/get/lang", "localhost:8080", "", "", false, 403},
		{"POST", "/api/db/set/lang", "localhost:8080", "https://example.org", "T", true, 403},
		{"POST", "/api/db/set/lang", "localhost:8080", "", "../../", true, 400},
		{"POST", "/api/db/set/catalog_version", "localhost:8080", "", "dummy", true, 400},
		{"POST", "/api/db/set/lang", "localhost:8080", "", "T", true, 204},
		{"GET", "/api/db/get/lang", "localhost:8080", "", "", true, 200},
		{"POST", "/api/db/set/note:2026:T:test", "localhost:8080", "", strings.Repeat("x", 257<<10), true, 413},
		{"GET", "/api/publications/nwt/config.json", "localhost:8080", "", "", true, 400},
		{"GET", "/api/db/set/lang?E", "localhost:8080", "", "", true, 404},
		{"GET", "/static/nwt.jpg", "localhost:8080", "", "", false, 200},
		{"GET", "/static/icons/chevron-down.svg", "localhost:8080", "", "", false, 200},
		{"GET", "/api/ping", "localhost:8080", "", "", false, 200},
	} {
		req := httptest.NewRequest(tc.method, "http://"+tc.host+tc.path, strings.NewReader(tc.value))
		if tc.header {
			req.Header.Set("X-JW-Study", "1")
		}
		req.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Error("missing CSP")
		}
		// Other sites must not detect the app by embedding its files.
		if w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
			t.Errorf("%s %s: missing resource policy", tc.method, tc.path)
		}
	}
	if string(helpers.Get("lang")) != "T" {
		t.Error("unexpected change of language")
	}
}

func TestChapterSafety(t *testing.T) {
	source := `<html><head><style>bad</style></head><body><script>bad()</script><p onclick="bad()">Texto</p><a href="javascript:bad()">x</a><img src="https://bad.example"><a href="chapter.xhtml#p1">Capítulo</a><svg onload="bad()"></svg></body></html>`
	got, err := safeChapter(strings.NewReader(source), "nwt", "book.xhtml")
	if err != nil || strings.Contains(got, "bad") || !strings.Contains(got, "#read/nwt/chapter.xhtml/p1") || !strings.Contains(got, "<p>Texto</p>") {
		t.Fatalf("%v: %s", err, got)
	}
}

func TestNotesSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	Port = 8080
	const key = "note:2026:T:nwt:chapter.xhtml"
	const value = `{"memo":"Olá, mundo","marks":[]}`
	for _, method := range []string{"POST", "GET"} {
		if err := helpers.DBInit(dir); err != nil {
			t.Fatal(err)
		}
		op := "set"
		if method == "GET" {
			op = "get"
		}
		req := httptest.NewRequest(method, "http://127.0.0.1:8080/api/db/"+op+"/"+key, strings.NewReader(value))
		req.Header.Set("X-JW-Study", "1")
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, req)
		if err := helpers.DBClose(); err != nil {
			t.Fatal(err)
		}
		if method == "POST" && w.Code != 204 {
			t.Fatal(w.Code)
		}
		if method == "GET" && (w.Code != 200 || !strings.Contains(w.Body.String(), "Olá, mundo")) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
