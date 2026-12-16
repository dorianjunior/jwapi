package jwhttp

import (
	"net/http"
	"testing"
)

func TestNoRedirectToOnlineLibrary(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://WOL.jw.org/pt/", nil)
	if client.CheckRedirect(req, nil) == nil {
		t.Fatal("unexpected redirect to online library")
	}
}

func TestPDFLink(t *testing.T) {
	for _, s := range []string{"http://jw.org/a.pdf", "https://jw.org.example.com/a.pdf", "https://user@jw.org/a.pdf", "https://jw.org:9000/a.pdf", "https://jw.org/a.html"} {
		if PDFLink(s) {
			t.Errorf("unexpected trust for %s", s)
		}
	}
	if !PDFLink("https://cfp2.jw-cdn.org/a/a.pdf") {
		t.Fatal("valid PDF denied")
	}
}
