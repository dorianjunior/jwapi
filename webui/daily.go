package webui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"golang.org/x/net/html"
)

// Only return text to the reader. Links and markup from the source stay out
// of both the JSON response and the rendered comment.
type dailyReading struct {
	Text    string `json:"text"`
	Comment string `json:"comment,omitempty"`
}

func paragraphText(p *html.Node) string {
	var text strings.Builder
	for node := range p.Descendants() {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

func parseDaily(doc *html.Node, date string) (dailyReading, error) {
	for node := range doc.Descendants() {
		if !strings.HasPrefix(attr(node, "data-date"), date+"T") {
			continue
		}
		var reading dailyReading
		var paragraphs []string
		for child := range node.Descendants() {
			switch {
			case child.Data == "p" && hasClass(child, "themeScrp"):
				reading.Text = paragraphText(child)
			case hasClass(child, "bodyTxt"):
				for p := range child.Descendants() {
					if p.Data == "p" {
						if text := paragraphText(p); text != "" {
							paragraphs = append(paragraphs, text)
						}
					}
				}
			}
		}
		if reading.Text != "" {
			reading.Comment = strings.Join(paragraphs, "\n\n")
			return reading, nil
		}
	}
	return dailyReading{}, errors.New("texto diário indisponível")
}

func fetchDaily(base string, d time.Time) (dailyReading, error) {
	address := fmt.Sprintf("https://wol.jw.org/%s/%d/%d/%d", base, d.Year(), d.Month(), d.Day())
	var body strings.Builder
	if err := jwhttp.Download(address, &body, 3<<20); err != nil {
		return dailyReading{}, err
	}
	doc, err := html.Parse(strings.NewReader(body.String()))
	if err != nil {
		return dailyReading{}, err
	}
	return parseDaily(doc, d.Format(time.DateOnly))
}

type wolLocale struct{ language, library string }

var wolLocales = map[string]wolLocale{
	"T": {"pt", "r5/lp-t"},
	"E": {"en", "r1/lp-e"},
	"S": {"es", "r4/lp-s"},
	"F": {"fr", "r30/lp-f"},
}

func (l wolLocale) path(view string) string {
	return "/" + l.language + "/wol/" + view + "/" + l.library
}

func daily(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	d, err := time.Parse(time.DateOnly, date)
	if err != nil || d.Year() < 2000 || d.Year() > 2100 {
		http.Error(w, "Data inválida", 400)
		return
	}
	lang := string(helpers.Get("lang"))
	locale, ok := wolLocales[lang]
	if !ok {
		http.Error(w, "Texto diário indisponível neste idioma.", 404)
		return
	}
	key := "daily:" + lang + ":" + date
	var reading dailyReading
	if json.Unmarshal(helpers.Get(key+":reading"), &reading) == nil && reading.Text != "" {
		respond(w, reading)
		return
	}
	reading, err = fetchDaily(strings.TrimPrefix(locale.path("h"), "/"), d)
	if err != nil {
		// Earlier versions cached just the verse. Keep it readable offline.
		if cached := helpers.Get(key); len(cached) > 0 {
			respond(w, dailyReading{Text: string(cached)})
			return
		}
		unavailable(w, err)
		return
	}
	data, _ := json.Marshal(reading)
	helpers.Set(key+":reading", data)
	respond(w, reading)
}
