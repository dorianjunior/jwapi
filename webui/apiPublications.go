package webui

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw"
	"golang.org/x/net/html"
)

var chapter = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9_.-]{0,120}\.xhtml$`)
var picture = regexp.MustCompile(`^(images/)?[a-zA-Z0-9_-][a-zA-Z0-9_.-]{0,160}\.(jpg|jpeg|png|webp|gif)$`)
var fragment = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,128}$`)
var span = regexp.MustCompile(`^[1-9][0-9]?$`)

func bookPath(code string) (string, error) {
	pub, issue, _ := strings.Cut(code, "_")
	lang := string(helpers.Get("lang"))
	book, err := libjw.GetPublication(pub, lang, "EPUB", issue)
	if err != nil {
		return "", err
	}
	return filepath.Join(helpers.GetDataDir(), book.Path, "OEBPS"), nil
}

func apiPublications(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	page := strings.TrimPrefix(r.URL.Path, "/api/publications/"+code+"/")
	if !chapter.MatchString(page) && !picture.MatchString(page) {
		http.Error(w, "Arquivo inválido", 400)
		return
	}
	if strings.HasPrefix(page, "wol-") && (studyCode.MatchString(code) || referenceCode.MatchString(code)) && string(helpers.Get("lang")) == "T" {
		body, err := wolArticle(code, page)
		if err != nil {
			unavailable(w, err)
			return
		}
		respond(w, map[string]string{"body": body})
		return
	}
	dir, err := bookPath(code)
	if err != nil {
		unavailable(w, err)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		unavailable(w, err)
		return
	}
	defer root.Close()
	f, err := root.Open(page)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if picture.MatchString(page) {
		var buf [512]byte
		n, _ := f.Read(buf[:])
		mime := http.DetectContentType(buf[:n])
		switch mime {
		case "image/png", "image/jpeg", "image/webp", "image/gif":
			w.Header().Set("Content-Type", mime)
			w.Write(buf[:n])
			io.Copy(w, f)
		default:
			http.Error(w, "Imagem inválida", 415)
		}
		return
	}
	info, err := f.Stat()
	if err != nil || info.Size() > 4<<20 {
		http.Error(w, "Capítulo muito grande", 413)
		return
	}
	body, err := safeChapter(f, code, page)
	if err != nil {
		unavailable(w, err)
		return
	}
	respond(w, map[string]string{"body": body})
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name && a.Namespace == "" {
			return a.Val
		}
	}
	return ""
}

// Rebuild EPUB text with a small set of elements. No source styles, active
// content, arbitrary attributes, external links or untrusted DOM identifiers.
func safeChapter(src io.Reader, code, page string) (string, error) {
	doc, err := html.Parse(src)
	if err != nil {
		return "", err
	}
	return safeContent(doc, code, page, false)
}

func safeContent(doc *html.Node, code, page string, study bool) (string, error) {
	var out bytes.Buffer
	var walk func(*html.Node, int) error
	walk = func(n *html.Node, depth int) error {
		if depth > 128 {
			return errors.New("documento complexo demais")
		}
		if n.Type == html.TextNode {
			out.WriteString(html.EscapeString(n.Data))
			return nil
		}
		if n.Namespace != "" || n.Type != html.ElementNode && n.Type != html.DocumentNode {
			return nil
		}
		tag := n.Data
		if study && (hasClass(n, "gen-field") || hasClass(n, "dc-screenReaderText") || attr(n, "aria-hidden") == "true") {
			return nil
		}
		switch tag {
		case "script", "style", "head", "iframe", "object", "embed", "template", "noscript", "form", "textarea", "video", "audio":
			return nil
		case "br", "hr":
			out.WriteString("<" + tag + ">")
			return nil
		case "img":
			if study {
				if m := wolImage.FindStringSubmatch(attr(n, "src")); m != nil {
					out.WriteString(`<img loading="lazy" src="/api/study-images/` + m[1] + `" alt="` + html.EscapeString(attr(n, "alt")) + `">`)
				}
				return nil
			}
			if src := attr(n, "src"); picture.MatchString(src) {
				out.WriteString(`<img loading="lazy" src="/api/publications/` + html.EscapeString(code) + "/" + src + `" alt="` + html.EscapeString(attr(n, "alt")) + `">`)
			}
			return nil
		case "a", "p", "span", "div", "strong", "em", "i", "b", "u", "s", "sub", "sup", "small", "blockquote", "ol", "ul", "li", "table", "tbody", "thead", "tr", "td", "th", "h1", "h2", "h3", "h4", "h5", "h6", "figure", "figcaption", "section", "aside", "header", "footer", "article":
			out.WriteString("<" + tag)
			if id := attr(n, "id"); fragment.MatchString(id) {
				out.WriteString(` id="epub-` + id + `"`)
			}
			if count := attr(n, "colspan"); tag == "td" && span.MatchString(count) {
				out.WriteString(` colspan="` + count + `"`)
			}
			if tag == "a" && !study {
				target, anchor, _ := strings.Cut(attr(n, "href"), "#")
				if target == "" {
					target = page
				}
				if chapter.MatchString(target) {
					link := "#read/" + code + "/" + target
					if fragment.MatchString(anchor) {
						link += "/" + anchor
					}
					out.WriteString(` href="` + html.EscapeString(link) + `"`)
				}
			}
			out.WriteByte('>')
		default:
			tag = ""
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := walk(c, depth+1); err != nil {
				return err
			}
		}
		if tag != "" {
			out.WriteString("</" + tag + ">")
		}
		return nil
	}
	err := walk(doc, 0)
	return out.String(), err
}
