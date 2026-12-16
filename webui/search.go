package webui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"golang.org/x/net/html"
)

type searchHit struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Snippet string `json:"snippet"`
	Anchor  string `json:"anchor,omitempty"`
}

type searchPage struct {
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
	Items    []searchHit `json:"items"`
	Citation *searchHit  `json:"citation,omitempty"`
}

var documentID = regexp.MustCompile(`^[0-9]{6,12}$`)
var verseID = regexp.MustCompile(`^v[0-9]{1,2}-[0-9]{1,3}-[0-9]{1,3}-[0-9]{1,2}$`)
var bibleQuery = regexp.MustCompile(`^[1-3]?\s*[\p{L} .]+[0-9]{1,3}(:[0-9]{1,3}([-–, ]+[0-9]{1,3})?)?$`)

func searchParams(in url.Values) (url.Values, error) {
	q := strings.TrimSpace(in.Get("q"))
	if q == "" || !utf8.ValidString(q) || utf8.RuneCountInString(q) > 200 || strings.ContainsAny(q, "\r\n\x00") {
		return nil, errors.New("Digite de 1 a 200 caracteres para pesquisar.")
	}
	params := url.Values{"q": {q}, "pg": {"1"}, "p": {"par"}, "r": {"occ"}}
	for key, options := range map[string][]string{
		"p":  {"par", "sen", "doc"},
		"r":  {"occ", "newest", "oldest"},
		"fc": {"bi", "w", "g", "bk", "it", "gloss", "dx", "mwb", "brch", "es", "yb", "trct"},
	} {
		value := in.Get(key)
		if value == "" {
			continue
		}
		if !slices.Contains(options, value) {
			return nil, errors.New("Filtro de pesquisa inválido.")
		}
		if key == "fc" {
			key = "fc[]"
		}
		params.Set(key, value)
	}
	if pg := in.Get("pg"); pg != "" {
		n, err := strconv.Atoi(pg)
		if err != nil || n < 1 || n > 10000 {
			return nil, errors.New("Página de pesquisa inválida.")
		}
		params.Set("pg", strconv.Itoa(n))
	}
	return params, nil
}

// Keep only text and local reader identifiers. In particular the provider's
// search links contain the query, which must not be stored with recent items.
func searchExcerpt(node *html.Node) (string, string) {
	var text strings.Builder
	var anchor string
	for n := range node.Descendants() {
		if n.Type == html.TextNode {
			if n.Parent.Data != "script" && n.Parent.Data != "style" && n.Data != "+" && n.Data != "*" {
				text.WriteString(n.Data)
			}
		} else if n.Data == "p" {
			text.WriteByte(' ')
		} else if anchor == "" && hasClass(n, "v") && verseID.MatchString(attr(n, "id")) {
			anchor = attr(n, "id")
		}
	}
	s := strings.Join(strings.Fields(text.String()), " ")
	if r := []rune(s); len(r) > 500 {
		s = string(r[:500]) + "…"
	}
	return s, anchor
}

func parseSearch(doc *html.Node, locale wolLocale) (searchPage, error) {
	result := searchPage{Items: []searchHit{}}
	empty := false
	for n := range doc.Descendants() {
		switch attr(n, "id") {
		case "searchResultsPageNumber":
			result.Page, _ = strconv.Atoi(attr(n, "value"))
		case "searchResultsPageSize":
			result.PageSize, _ = strconv.Atoi(attr(n, "value"))
		case "searchResultsTotal":
			result.Total, _ = strconv.Atoi(attr(n, "value"))
		case "noResultsProximity":
			empty = true
		}
		// Topic suggestions are separate from the paginated, filtered results.
		if n.Data != "ul" || !hasClass(n, "resultContentDocument") {
			continue
		}
		var hit searchHit
		for child := range n.Descendants() {
			switch {
			case child.Data == "a" && hasClass(child, "lnk"):
				path, _, _ := strings.Cut(attr(child, "href"), "?")
				hit.ID = strings.TrimPrefix(path, locale.path("d")+"/")
				hit.Title = paragraphText(child)
			case hasClass(child, "searchResult"):
				hit.Snippet, hit.Anchor = searchExcerpt(child)
			case hasClass(child, "ref"):
				hit.Source = paragraphText(child)
			}
		}
		if documentID.MatchString(hit.ID) && hit.Title != "" {
			result.Items = append(result.Items, hit)
		}
	}
	if !empty && (len(result.Items) == 0 || result.Total < 1 || result.PageSize < 1 || result.Page < 1) {
		return result, errors.New("formato de pesquisa desconhecido")
	}
	return result, nil
}

// The lookup view resolves a reference to an exact verse. The ordinary
// search view instead lists documents that mention that reference.
func parseCitation(doc *html.Node, locale wolLocale) *searchHit {
	var hit searchHit
	for n := range doc.Descendants() {
		switch {
		case hasClass(n, "cardLine1"):
			hit.Title = paragraphText(n)
		case hasClass(n, "cardLine2"):
			hit.Source = paragraphText(n)
		case n.Data == "li" && hasClass(n, "bibleCitation"):
			hit.Snippet, hit.Anchor = searchExcerpt(n)
			for a := range n.Descendants() {
				if path, ok := strings.CutPrefix(attr(a, "href"), locale.path("dx")+"/"); ok {
					hit.ID, _, _ = strings.Cut(path, "/")
					if documentID.MatchString(hit.ID) && hit.Title != "" && hit.Anchor != "" {
						return &hit
					}
				}
			}
			return nil
		}
	}
	return nil
}

func searchDocument(ctx context.Context, path string) (*html.Node, error) {
	var src strings.Builder
	if err := jwhttp.DownloadContext(ctx, "https://wol.jw.org"+path, &src, 4<<20); err != nil {
		return nil, err
	}
	return html.Parse(strings.NewReader(src.String()))
}

func apiSearch(w http.ResponseWriter, r *http.Request) {
	params, err := searchParams(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	locale, ok := wolLocales[string(helpers.Get("lang"))]
	if !ok {
		http.Error(w, "A pesquisa está disponível em português, inglês, espanhol e francês. Altere o idioma em Configurações.", http.StatusNotFound)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	doc, err := searchDocument(ctx, locale.path("s")+"?"+params.Encode())
	if err != nil {
		http.Error(w, "Não foi possível pesquisar. Confira a conexão e tente novamente.", http.StatusBadGateway)
		return
	}
	results, err := parseSearch(doc, locale)
	if err != nil {
		http.Error(w, "Não foi possível ler os resultados da Biblioteca On-line.", http.StatusBadGateway)
		return
	}
	if q, fc := params.Get("q"), params.Get("fc[]"); params.Get("pg") == "1" && (fc == "" || fc == "bi") && bibleQuery.MatchString(q) {
		lookup, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		if citation, err := searchDocument(lookup, locale.path("l")+"?q="+url.QueryEscape(q)); err == nil {
			results.Citation = parseCitation(citation, locale)
		}
	}
	respond(w, results)
}

type searchArticle struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func apiSearchArticle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	lang := string(helpers.Get("lang"))
	locale, ok := wolLocales[lang]
	if !ok || !documentID.MatchString(id) {
		http.Error(w, "Documento inválido.", http.StatusBadRequest)
		return
	}
	var article searchArticle
	key := "wol:document:" + lang + ":" + id
	if json.Unmarshal(helpers.Get(key), &article) == nil && article.Body != "" {
		respond(w, article)
		return
	}
	doc, err := searchDocument(r.Context(), locale.path("d")+"/"+id)
	if err != nil {
		unavailable(w, err)
		return
	}
	for n := range doc.Descendants() {
		if n.Data == "title" {
			article.Title, _, _ = strings.Cut(paragraphText(n), " — ")
			break
		}
	}
	article.Body, err = wolBody(doc, "wol", id)
	if err != nil || article.Title == "" || article.Body == "" {
		http.Error(w, "Documento indisponível.", http.StatusBadGateway)
		return
	}
	data, _ := json.Marshal(article)
	helpers.Set(key, data)
	respond(w, article)
}
