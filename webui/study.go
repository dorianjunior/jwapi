package webui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"github.com/dorianjunior/jwapi/libjw/structs"
	"golang.org/x/net/html"
)

const wol = "https://wol.jw.org/pt/wol/"

var studyCode = regexp.MustCompile("^(w|mwb)_(20[0-9]{2})(0[1-9]|1[0-2])$")
var wolDocument = regexp.MustCompile("^/pt/wol/d/r5/lp-t/([0-9]{6,12})$")
var wolImage = regexp.MustCompile("^/pt/wol/mp/r5/lp-t/((?:mwb|w)[0-9]{2}/[0-9]{4}/[0-9]{1,8})$")

var months = [...]string{"", "janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

func fetchWOL(path string) (*html.Node, error) {
	var body strings.Builder
	if err := jwhttp.Download(wol+path, &body, 4<<20); err != nil {
		return nil, err
	}
	return html.Parse(strings.NewReader(body.String()))
}

func hasClass(node *html.Node, class string) bool {
	for _, name := range strings.Fields(attr(node, "class")) {
		if name == class {
			return true
		}
	}
	return false
}

// Match the actual meeting links, not the monthly magazine's publication date.
func weeklyDocs(doc *html.Node) map[string]string {
	out := make(map[string]string)
	for a := range doc.Descendants() {
		if a.Data != "a" {
			continue
		}
		match := wolDocument.FindStringSubmatch(attr(a, "href"))
		if match == nil {
			continue
		}
		for _, pub := range []string{"w", "mwb"} {
			if hasClass(a, "pub-"+pub) && out[pub] == "" {
				out[pub] = "wol-" + match[1] + ".xhtml"
			}
		}
	}
	return out
}

func currentStudy(pub string) string {
	year, week := time.Now().In(time.FixedZone("BRT", -3*3600)).ISOWeek()
	key := fmt.Sprintf("wol:week:%d:%d", year, week)
	var docs map[string]string
	if json.Unmarshal(helpers.Get(key), &docs) != nil {
		doc, err := fetchWOL(fmt.Sprintf("meetings/r5/lp-t/%d/%d", year, week))
		if err != nil {
			return ""
		}
		docs = weeklyDocs(doc)
		if len(docs) > 0 {
			b, _ := json.Marshal(docs)
			helpers.Set(key, b)
		}
	}
	return docs[pub]
}

func studyChapters(doc *html.Node) []structs.PublicationChapter {
	var chapters []structs.PublicationChapter
	seen := map[string]bool{}
	for a := range doc.Descendants() {
		if a.Data != "a" || !hasClass(a, "cardContainer") {
			continue
		}
		match := wolDocument.FindStringSubmatch(attr(a, "href"))
		if match == nil || seen[match[1]] {
			continue
		}
		var lines []string
		for line := range a.Descendants() {
			if !hasClass(line, "cardLine1") && !hasClass(line, "cardLine2") {
				continue
			}
			if title := paragraphText(line); title != "" {
				lines = append(lines, title)
			}
		}
		if len(lines) == 0 {
			continue
		}
		seen[match[1]] = true
		chapters = append(chapters, structs.PublicationChapter{Title: strings.Join(lines, " · "), URL: "wol-" + match[1] + ".xhtml"})
	}
	return chapters
}

func wolIndex(code string) ([]structs.PublicationChapter, string, error) {
	if referenceCode.MatchString(code) {
		return referenceIndex(code)
	}
	m := studyCode.FindStringSubmatch(code)
	if m == nil {
		return nil, "", errors.New("edição inválida")
	}
	date, _ := time.Parse("200601", m[2]+m[3])
	month := months[date.Month()]
	title := "A Sentinela — Estudo"
	path := "a-sentinela/a-sentinela-" + m[2] + "/edição-de-estudo/" + month
	if m[1] == "mwb" {
		title = "Nossa Vida e Ministério Cristão — Apostila"
		path = "apostilas/apostila-vida-e-ministério-" + m[2] + "/" + month
	}
	title += " · " + month + " de " + m[2]
	return wolChapters(code, title, "library/r5/lp-t/todas-as-publicações/"+path)
}

func wolChapters(code, title, path string) ([]structs.PublicationChapter, string, error) {
	var chapters []structs.PublicationChapter
	key := "wol:index:" + code
	if json.Unmarshal(helpers.Get(key), &chapters) == nil && len(chapters) > 0 {
		return chapters, title, nil
	}
	doc, err := fetchWOL(path)
	if err != nil {
		return nil, "", err
	}
	chapters = studyChapters(doc)
	if len(chapters) == 0 {
		return nil, "", errors.New("índice indisponível")
	}
	b, _ := json.Marshal(chapters)
	helpers.Set(key, b)
	return chapters, title, nil
}

// WOL articles use the same sanitized reading surface and note
// storage as EPUB chapters. Links must belong to the requested issue.
func wolArticle(code, page string) (string, error) {
	chapters, _, err := wolIndex(code)
	if err != nil {
		return "", err
	}
	for _, ch := range chapters {
		if ch.URL != page {
			continue
		}
		key := "wol:article:" + code + ":" + page
		if cached := helpers.Get(key); len(cached) > 0 {
			return string(cached), nil
		}
		doc, err := fetchWOL("d/r5/lp-t/" + strings.TrimSuffix(strings.TrimPrefix(page, "wol-"), ".xhtml"))
		if err != nil {
			return "", err
		}
		body, err := wolBody(doc, code, page)
		if err == nil && len(body) > 0 {
			helpers.Set(key, []byte(body))
		}
		return body, err
	}
	return "", errors.New("artigo indisponível")
}

func wolBody(doc *html.Node, code, page string) (string, error) {
	for node := range doc.Descendants() {
		if node.Data != "article" || attr(node, "id") != "article" {
			continue
		}
		for child := range node.Descendants() {
			if hasClass(child, "scalableui") {
				return safeContent(child, code, page, true)
			}
		}
	}
	return "", errors.New("artigo indisponível")
}

func studyImage(w http.ResponseWriter, r *http.Request) {
	path := "/pt/wol/mp/r5/lp-t/" + r.PathValue("path")
	if !wolImage.MatchString(path) {
		http.NotFound(w, r)
		return
	}
	var buf strings.Builder
	if err := jwhttp.Download("https://wol.jw.org"+path, &buf, 8<<20); err != nil {
		unavailable(w, err)
		return
	}
	data := buf.String()
	mime := http.DetectContentType([]byte(data[:min(512, len(data))]))
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		w.Header().Set("Content-Type", mime)
		w.Write([]byte(data))
	default:
		http.Error(w, "Imagem inválida", 415)
	}
}
