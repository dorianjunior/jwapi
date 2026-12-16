package webui

import (
	"golang.org/x/net/html"
	"net/url"
	"strings"
	"testing"
)

func mustParse(t *testing.T, source string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestSearchParamsValidation(t *testing.T) {
	params, err := searchParams(url.Values{"q": {"esperança"}, "fc": {"bi"}, "pg": {"2"}})
	if err != nil || params.Get("q") != "esperança" || params.Get("fc[]") != "bi" || params.Get("pg") != "2" || params.Get("p") != "par" {
		t.Fatal(params, err)
	}
	for _, bad := range []url.Values{
		{"q": {""}},
		{"q": {"x"}, "fc": {"zzz"}},
		{"q": {"x"}, "p": {"zzz"}},
		{"q": {"x"}, "r": {"zzz"}},
		{"q": {"x"}, "pg": {"0"}},
		{"q": {"x"}, "pg": {"abc"}},
		{"q": {strings.Repeat("a", 201)}},
	} {
		if _, err := searchParams(bad); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}

func TestParseSearchDocument(t *testing.T) {
	doc := mustParse(t, `
<input id="searchResultsPageNumber" value="1">
<input id="searchResultsPageSize" value="40">
<input id="searchResultsTotal" value="2">
<ul class="resultContentDocument">
  <li><a class="lnk" href="/pt/wol/d/r5/lp-t/1954605?q=esperança">Perseverança mediante esperança</a>
  <div class="searchResult"><p>“Regozijai-vos na <span class="v" id="v1-2-3-1">esperança</span>.”</p></div>
  <div class="ref">w55 1/7 págs. 114-119</div></li>
</ul>
<ul class="other"><li><a class="lnk" href="/pt/wol/d/r5/lp-t/999999">Sugestão ignorada</a></li></ul>`)
	page, err := parseSearch(doc, wolLocales["T"])
	if err != nil || page.Total != 2 || len(page.Items) != 1 {
		t.Fatal(page, err)
	}
	hit := page.Items[0]
	if hit.ID != "1954605" || hit.Anchor != "v1-2-3-1" || !strings.Contains(hit.Snippet, "esperança") {
		t.Fatal(hit)
	}
	if strings.Contains(hit.ID, "?") {
		t.Fatal("query must not leak into the document id")
	}
}

func TestParseCitationReference(t *testing.T) {
	doc := mustParse(t, `
<div class="cardLine1">João 3:16</div><div class="cardLine2">Tradução do Novo Mundo</div>
<ul><li class="bibleCitation"><p><span class="v" id="v43-3-16-1">16 “Porque Deus amou tanto o mundo...”</span></p>
<a href="/pt/wol/dx/r5/lp-t/1001070147">João</a></li></ul>`)
	hit := parseCitation(doc, wolLocales["T"])
	if hit == nil || hit.ID != "1001070147" || hit.Anchor != "v43-3-16-1" || hit.Title != "João 3:16" {
		t.Fatal(hit)
	}
}

func TestParseSearchUnknownAndEmpty(t *testing.T) {
	doc := mustParse(t, `<div id="noResultsProximity">Nenhum resultado</div>`)
	page, err := parseSearch(doc, wolLocales["T"])
	if err != nil || len(page.Items) != 0 {
		t.Fatal(page, err)
	}
	doc = mustParse(t, `<p>formato inesperado</p>`)
	if _, err := parseSearch(doc, wolLocales["T"]); err == nil {
		t.Fatal("expected unknown-format error")
	}
}
