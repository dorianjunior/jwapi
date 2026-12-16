package webui

import (
	"golang.org/x/net/html"
	"strings"
	"testing"
)

func TestStudyIndexAndWeeklySelection(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`
 <a class="pub-w cardContainer" href="/pt/wol/d/r5/lp-t/2026602"><div class="cardLine1">14-20 de dezembro</div><div class="cardLine2">Estudo</div></a>
 <a class="pub-mwb cardContainer" href="/pt/wol/d/r5/lp-t/202026407"><div class="cardLine1">Apostila</div></a>
 <a class="cardContainer" href="https://example.org/123456"><div class="cardLine1">Externo</div></a>`))
	if err != nil {
		t.Fatal(err)
	}
	docs := weeklyDocs(doc)
	chapters := studyChapters(doc)
	if len(chapters) != 2 || chapters[0].URL != "wol-2026602.xhtml" || chapters[0].URL != docs["w"] || chapters[1].URL != docs["mwb"] || chapters[0].Title != "14-20 de dezembro · Estudo" {
		t.Fatal(chapters, docs)
	}
}
func TestStudySafety(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`<p>Estudo</p><script>bad()</script><a href="https://bad.example">Texto</a><div class="gen-field">bad</div><img src="/pt/wol/mp/r5/lp-t/w26/2026/598"><img src="https://bad.example/unsafe.png">`))
	if err != nil {
		t.Fatal(err)
	}
	body, err := safeContent(doc, "w_202610", "wol-2026602.xhtml", true)
	if err != nil || strings.Contains(body, "bad") || !strings.Contains(body, "Estudo") || !strings.Contains(body, "/api/study-images/w26/2026/598") {
		t.Fatal(err, body)
	}
}
