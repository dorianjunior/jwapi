package webui

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/structs"
	"golang.org/x/net/html"
)

const insightPath = "library/r5/lp-t/todas-as-publicações/estudo-perspicaz"
const glossaryPath = "publication/r5/lp-t/nwtstg"

var referenceCode = regexp.MustCompile("^ref-(it|nwtstg)-([a-z]|suplementos)$")
var glossaryOffset = regexp.MustCompile("^[0-9]{1,5}$")

type referenceSection struct {
	Title  string `json:"title"`
	Code   string `json:"code"`
	Offset string `json:"offset,omitempty"`
}

// WOL uses slugs for Insight but numeric offsets for the glossary. Keep the
// letter in the reader URL so notes don't depend on the order of terms.
func referenceLetters(doc *html.Node, book string) []referenceSection {
	var sections []referenceSection
	for a := range doc.Descendants() {
		if a.Data != "a" {
			continue
		}
		href := attr(a, "href")
		section := referenceSection{Title: paragraphText(a)}
		if book == "it" {
			slug, ok := strings.CutPrefix(href, "/pt/wol/"+insightPath+"/")
			if !ok || !hasClass(a, "cardContainer") {
				continue
			}
			section.Code = "ref-it-" + slug
		} else {
			offset, ok := strings.CutPrefix(href, "/pt/wol/"+glossaryPath+"/")
			if !ok || !glossaryOffset.MatchString(offset) || !hasClass(a.Parent, "viewPage") {
				continue
			}
			section.Code = "ref-nwtstg-" + strings.ToLower(section.Title)
			section.Offset = offset
		}
		if section.Title != "" && referenceCode.MatchString(section.Code) {
			sections = append(sections, section)
		}
	}
	return sections
}

func referenceDirectory(book string) ([]referenceSection, error) {
	var sections []referenceSection
	key := "wol:letters:" + book
	if json.Unmarshal(helpers.Get(key), &sections) == nil && len(sections) > 0 {
		return sections, nil
	}
	path := insightPath
	if book == "nwtstg" {
		path = glossaryPath
	}
	doc, err := fetchWOL(path)
	if err != nil {
		return nil, err
	}
	sections = referenceLetters(doc, book)
	if len(sections) == 0 {
		return nil, errors.New("lista de letras indisponível")
	}
	data, _ := json.Marshal(sections)
	helpers.Set(key, data)
	return sections, nil
}

func apiReference(w http.ResponseWriter, r *http.Request) {
	book := r.PathValue("book")
	if (book != "it" && book != "nwtstg") || string(helpers.Get("lang")) != "T" {
		http.NotFound(w, r)
		return
	}
	sections, err := referenceDirectory(book)
	if err != nil {
		unavailable(w, err)
		return
	}
	respond(w, sections)
}

func referenceIndex(code string) ([]structs.PublicationChapter, string, error) {
	m := referenceCode.FindStringSubmatch(code)
	if m == nil {
		return nil, "", errors.New("referência inválida")
	}
	sections, err := referenceDirectory(m[1])
	if err != nil {
		return nil, "", err
	}
	for _, section := range sections {
		if section.Code == code {
			title, path := "Estudo Perspicaz", insightPath+"/"+m[2]
			if m[1] == "nwtstg" {
				title, path = "Glossário", glossaryPath+"/"+section.Offset
			}
			return wolChapters(code, title+" · "+section.Title, path)
		}
	}
	return nil, "", errors.New("letra indisponível")
}
