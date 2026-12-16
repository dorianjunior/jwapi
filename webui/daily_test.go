package webui

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dorianjunior/jwapi/helpers"
	htmldata "github.com/dorianjunior/jwapi/webui/html"
	"golang.org/x/net/html"
)

func TestDailyCommentStaysLocal(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`
		<div data-date="2026-12-14T00:00:00Z"><p class="themeScrp">Outro dia</p></div>
		<div data-date="2026-12-15T00:00:00Z">
			<p class="themeScrp"><em>Versículo</em> <a href="/reference">1:1</a></p>
			<div class="bodyTxt"><p>Primeiro <a href="https://example.org/">trecho</a>.</p><p>Segundo.</p></div>
			<a href="/book">Navegação</a>
		</div>`))
	if err != nil {
		t.Fatal(err)
	}
	reading, err := parseDaily(doc, "2026-12-15")
	if err != nil || reading.Text != "Versículo 1:1" || reading.Comment != "Primeiro trecho.\n\nSegundo." {
		t.Fatal(reading, err)
	}
	if err := helpers.DBInit(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer helpers.DBClose()
	data, _ := json.Marshal(reading)
	if err := helpers.Set("lang", []byte("T")); err != nil {
		t.Fatal(err)
	}
	if err := helpers.Set("daily:T:2026-12-15:reading", data); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/api/daily/2026-12-15", nil)
	req.SetPathValue("date", "2026-12-15")
	w := httptest.NewRecorder()
	daily(w, req)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != string(data) || strings.Contains(w.Body.String(), `"url"`) {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestNoLibraryRedirects(t *testing.T) {
	for _, name := range []string{"index.html", "static/app.js", "static/pdf-reader.mjs"} {
		src, err := htmldata.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(src)), "wol.jw.org") || strings.Contains(string(src), "daily.url") {
			t.Errorf("%s exposes an external library link", name)
		}
	}
}
