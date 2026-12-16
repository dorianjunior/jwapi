package webui

import (
	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"github.com/dorianjunior/jwapi/libjw/structs"
	"html"
	"net/http"
	"path/filepath"
	"strings"
)

func apiPublicationIndex(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	pub, issue, _ := strings.Cut(code, "_")
	lang := string(helpers.Get("lang"))
	mode := r.URL.Query().Get("format")
	if lang == "T" && referenceCode.MatchString(code) {
		chapters, title, err := wolIndex(code)
		if err != nil {
			unavailable(w, err)
			return
		}
		respond(w, map[string]any{"title": title, "chapters": chapters, "study": true})
		return
	}
	// Older tabs only understand chapter lists and external PDF links. Serve
	// those tabs readable chapters as well, with this week's article first.
	if lang == "T" && studyCode.MatchString(code) && (mode == "text" || mode == "") {
		chapters, title, err := wolIndex(code)
		if err == nil {
			start := chapters[0].URL
			current := currentStudy(pub)
			for i, ch := range chapters {
				if ch.URL == current {
					start = ch.URL
					if mode == "" && i > 0 {
						chapters = append(chapters[i:], chapters[:i]...)
					}
					break
				}
			}
			respond(w, map[string]any{"title": title, "chapters": chapters, "start": start, "study": true})
			return
		}
	}
	if mode == "pdf" && studyCode.MatchString(code) {
		if !servePDFIndex(w, pub, lang, issue) {
			http.Error(w, "PDF indisponível para esta edição.", 404)
		}
		return
	}
	dir, err := bookPath(code)
	if err != nil {
		if servePDFIndex(w, pub, lang, issue) {
			return
		}
		unavailable(w, err)
		return
	}
	content, err := libjw.DecodeContentOpf(filepath.Join(dir, "content.opf"))
	if err != nil {
		unavailable(w, err)
		return
	}
	toc, _ := libjw.DecodeContentToc(filepath.Join(dir, "toc.ncx"))
	titles := map[string]string{}
	for _, entry := range toc.NavMap.NavPoint {
		file, _, _ := strings.Cut(entry.Content.Src, "#")
		titles[file] = entry.NavLabel.Text
	}
	items := map[string]structs.PublicationChapter{}
	var order []string
	for _, item := range content.Manifest.Items {
		if item.MediaType != "application/xhtml+xml" || !chapter.MatchString(item.Href) || item.ID == "cover" || item.Href == "cover.xhtml" || item.Href == "toc.xhtml" || strings.Contains(item.Properties, "nav") {
			continue
		}
		title := titles[item.Href]
		if title == "" {
			title = item.ID
		}
		items[item.ID] = structs.PublicationChapter{Title: title, URL: item.Href}
		order = append(order, item.ID)
	}
	var chapters []structs.PublicationChapter
	add := func(id string) {
		if ch, ok := items[id]; ok {
			chapters = append(chapters, ch)
			delete(items, id)
		}
	}
	for _, ref := range content.Spine.ItemRefs {
		add(ref.IDRef)
	}
	for _, id := range order {
		add(id)
	}
	respond(w, map[string]any{"title": content.Metadata.DCTitle, "chapters": chapters})
}

func servePDFIndex(w http.ResponseWriter, pub, lang, issue string) bool {
	if !libjw.ValidEdition(pub, lang, issue) {
		return false
	}
	info, _ := jwhttp.ApisPubMediaGETPUBMEDIALINKS(lang, pub, "PDF", issue)
	for _, file := range info.Files[lang]["PDF"] {
		if !jwhttp.PDFLink(file.File.URL) {
			continue
		}
		id, err := cachePDF(file.File.URL, file.File.Checksum)
		if err != nil {
			unavailable(w, err)
			return true
		}
		respond(w, map[string]string{"title": html.UnescapeString(info.PubName + " " + info.FormattedDate), "pdf": "/api/pdf/" + id})
		return true
	}
	return false
}
