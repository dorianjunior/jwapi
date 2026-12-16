package webui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dorianjunior/jwapi/helpers"
)

func TestInlinePDF(t *testing.T) {
	Port = 8080
	previous := helpers.GetDataDir()
	helpers.SetDataDir(t.TempDir())
	defer helpers.SetDataDir(previous)
	if err := helpers.Mkdir(pdfDir()); err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(pdfDir(), id+".pdf"), []byte("%PDF-1.7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	h := handler()
	for _, tc := range []struct {
		id     string
		access bool
		status int
	}{
		{id, false, 403},
		{"unknown", true, 404},
		{id, true, 206},
	} {
		req := httptest.NewRequest("GET", "http://localhost:8080/api/pdf/"+tc.id, nil)
		if tc.access {
			req.Header.Set("X-JW-Study", "1")
		}
		req.Header.Set("Range", "bytes=0-4")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("status %d, want %d", w.Code, tc.status)
		}
		if w.Code == 206 && (w.Body.String() != "%PDF-" || w.Header().Get("Content-Type") != "application/pdf" || w.Header().Get("Content-Disposition") != "inline") {
			t.Fatal("expected inline PDF byte range")
		}
	}
}
