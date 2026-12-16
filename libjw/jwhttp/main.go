// Package jwhttp handles downloads from the publication provider.
package jwhttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func trusted(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && u.User == nil && u.Port() == "" &&
		(host == "jw.org" || strings.HasSuffix(host, ".jw.org") || strings.HasSuffix(host, ".jw-cdn.org"))
}

var client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	host := strings.TrimSuffix(strings.ToLower(req.URL.Hostname()), ".")
	if host == "wol.jw.org" || len(via) >= 5 || !trusted(req.URL) {
		return errors.New("redirecionamento não autorizado")
	}
	return nil
}}

func Download(address string, dst io.Writer, limit int64) error {
	return DownloadContext(context.Background(), address, dst, limit)
}

func DownloadContext(ctx context.Context, address string, dst io.Writer, limit int64) error {
	u, err := url.Parse(address)
	if err != nil || !trusted(u) {
		return errors.New("origem não autorizada")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JW.org retornou HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return errors.New("download muito grande")
	}
	n, err := io.Copy(dst, io.LimitReader(resp.Body, limit+1))
	if n > limit {
		return errors.New("download muito grande")
	}
	return err
}

func httpGet(address string) []byte {
	var body strings.Builder
	if err := Download(address, &body, 8<<20); err != nil {
		return nil
	}
	return []byte(body.String())
}

// PDFLink permits only provider-hosted HTTPS PDFs, never arbitrary API URLs.
func PDFLink(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && trusted(u) && strings.HasSuffix(strings.ToLower(u.Path), ".pdf")
}
