package webui

import (
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
)

var pdfID = regexp.MustCompile("^[a-f0-9]{64}$")
var pdfLock sync.Mutex

func pdfDir() string { return filepath.Join(helpers.GetDataDir(), "pdf") }

// Only publication metadata can supply a download URL. The browser receives
// an opaque local identifier, never a redirect or the CDN's attachment header.
func cachePDF(address, checksum string) (string, error) {
	if !jwhttp.PDFLink(address) {
		return "", errors.New("origem de PDF inválida")
	}
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(address+"\x00"+checksum)))
	dir := pdfDir()
	path := filepath.Join(dir, id+".pdf")
	pdfLock.Lock()
	defer pdfLock.Unlock()
	if _, err := os.Stat(path); err == nil {
		return id, nil
	}
	if err := helpers.Mkdir(dir); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".pdf-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	// MD5 checks transfer integrity against the provider's metadata only.
	sum := md5.New()
	if err := jwhttp.Download(address, io.MultiWriter(f, sum), 128<<20); err != nil {
		return "", err
	}
	var header [5]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || string(header[:]) != "%PDF-" {
		return "", errors.New("arquivo PDF inválido")
	}
	if checksum != "" && !strings.EqualFold(checksum, fmt.Sprintf("%x", sum.Sum(nil))) {
		return "", errors.New("PDF corrompido")
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return id, os.Rename(f.Name(), path)
}

func apiPDF(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !pdfID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	f, err := os.OpenInRoot(pdfDir(), id+".pdf")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline")
	http.ServeContent(w, r, "publicacao.pdf", info.ModTime(), f)
}
