package jwhttp

import "testing"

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
