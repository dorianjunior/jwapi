package webui

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw"
)

type Publication struct {
	Title      string `json:"title"`
	Code       string `json:"code"`
	Type       int    `json:"type"`
	Year       int    `json:"year"`
	ShortTitle string `json:"shortTitle,omitempty"`
}

func apiUpdateCatalog(w http.ResponseWriter, r *http.Request) {
	if err := libjw.GetCatalog(true); err != nil {
		unavailable(w, err)
		return
	}
	w.WriteHeader(204)
}

func apiPublicationList(w http.ResponseWriter, r *http.Request) {
	lang := string(helpers.Get("lang"))
	id := -1
	for k, v := range libjw.MepsMap {
		if v == lang {
			id = k
			break
		}
	}
	if id < 0 {
		http.Error(w, "Sem catálogo para este idioma", 404)
		return
	}
	if err := libjw.GetCatalog(false); err != nil {
		log.Println("Falha ao atualizar o catálogo", err)
	}
	pubs, err := libjw.Catalog(id)
	if err != nil {
		unavailable(w, err)
		return
	}
	result := []Publication{}
	seen := map[string]bool{}
	for _, p := range pubs {
		title := p.Title
		if p.IssueTitle != "" {
			title = p.IssueTitle
		}
		code := p.KeySymbol
		if p.IssueTagNumber != 0 {
			issue := fmt.Sprint(p.IssueTagNumber)
			if len(issue) == 8 {
				issue = strings.TrimSuffix(issue, "00")
			}
			code += "_" + issue
		}
		if !seen[code] && title != "" {
			item := Publication{Title: title, Code: code, Type: p.PublicationTypeID, Year: p.Year}
			if p.IssueTagNumber == 0 && p.ShortTitle != title {
				item.ShortTitle = p.ShortTitle
			}
			result = append(result, item)
			seen[code] = true
		}
	}
	respond(w, result)
}

func apiLanguages(w http.ResponseWriter, r *http.Request) {
	result := map[string]string{"T": "Português (Brasil)", "E": "English", "S": "Español", "F": "Français"}
	for _, lang := range libjw.GetLanguages().Languages {
		if _, ok := result[lang.Langcode]; !ok && lang.VernacularName != "" && libjw.LanguageCode.MatchString(lang.Langcode) {
			result[lang.Langcode] = lang.VernacularName
		}
	}
	respond(w, result)
}
