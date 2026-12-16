package webui

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"golang.org/x/net/html"
)

func daily(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	d, err := time.Parse(time.DateOnly, date)
	if err != nil || d.Year() < 2000 || d.Year() > 2100 {
		http.Error(w, "Data inválida", 400)
		return
	}
	lang := string(helpers.Get("lang"))
	base := map[string]string{"T": "pt/wol/h/r5/lp-t", "E": "en/wol/h/r1/lp-e", "S": "es/wol/h/r4/lp-s", "F": "fr/wol/h/r30/lp-f"}[lang]
	if base == "" {
		http.Error(w, "Texto diário indisponível neste idioma.", 404)
		return
	}
	address := fmt.Sprintf("https://wol.jw.org/%s/%d/%d/%d", base, d.Year(), d.Month(), d.Day())
	key := "daily:" + lang + ":" + date
	text := string(helpers.Get(key))
	if text == "" {
		var body strings.Builder
		if err := jwhttp.Download(address, &body, 3<<20); err != nil {
			unavailable(w, err)
			return
		}
		doc, err := html.Parse(strings.NewReader(body.String()))
		if err != nil {
			unavailable(w, err)
			return
		}
		for node := range doc.Descendants() {
			if !strings.HasPrefix(attr(node, "data-date"), date+"T") {
				continue
			}
			for p := range node.Descendants() {
				if p.Data != "p" || attr(p, "class") != "themeScrp" {
					continue
				}
				for part := range p.Descendants() {
					if part.Type == html.TextNode {
						text += part.Data
					}
				}
				break
			}
			break
		}
		if text == "" {
			unavailable(w, errors.New("texto diário indisponível"))
			return
		}
		helpers.Set(key, []byte(text))
	}
	respond(w, map[string]string{"text": text, "url": address})
}
