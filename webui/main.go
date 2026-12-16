package webui

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	htmldata "github.com/dorianjunior/jwapi/webui/html"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var SPort = "8080"
var Port int

func Start() (func(), error) {
	address := "127.0.0.1"
	if os.Getenv("JW_CONTAINER") == "1" {
		address = "0.0.0.0"
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort(address, SPort))
	if err != nil {
		return nil, err
	}
	Port = listener.Addr().(*net.TCPAddr).Port
	srv := &http.Server{Handler: handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 3 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Print(err)
		}
	}()
	log.Printf("JW Study 2026 em http://127.0.0.1:%d (escutando em %s)", Port, listener.Addr())
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}, nil
}
func handler() http.Handler {
	// The slim runtime image may not include the system MIME database.
	mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(htmldata.Files))
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "pong") })
	mux.HandleFunc("GET /api/db/get/{key}", apiDBget)
	mux.HandleFunc("POST /api/db/set/{key}", apiDBset)
	mux.HandleFunc("GET /api/publicationList", apiPublicationList)
	mux.HandleFunc("GET /api/reference/{book}", apiReference)
	mux.HandleFunc("GET /api/publications/{code}/", apiPublications)
	mux.HandleFunc("GET /api/publications_index/{code}", apiPublicationIndex)
	mux.HandleFunc("GET /api/pdf/{id}", apiPDF)
	mux.HandleFunc("GET /api/study-images/{path...}", studyImage)
	mux.HandleFunc("POST /api/updateCatalog", apiUpdateCatalog)
	mux.HandleFunc("GET /api/languages", apiLanguages)
	mux.HandleFunc("GET /api/daily/{date}", daily)
	mux.HandleFunc("GET /api/search", apiSearch)
	mux.HandleFunc("GET /api/search/{id}", apiSearchArticle)
	// Set by the Android app, where other apps can reach the loopback port.
	token := os.Getenv("JW_TOKEN")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; frame-src 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		host, port, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") || port != strconv.Itoa(Port) {
			http.Error(w, "Host inválido", 403)
			return
		}
		if token != "" {
			cookie, err := r.Cookie("jw_token")
			if err != nil || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(token)) != 1 {
				http.Error(w, "Acesso local protegido", 403)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/ping" {
			origin := r.Header.Get("Origin")
			site := r.Header.Get("Sec-Fetch-Site")
			image := (strings.HasPrefix(r.URL.Path, "/api/publications/") || strings.HasPrefix(r.URL.Path, "/api/study-images/")) && r.Header.Get("Sec-Fetch-Dest") == "image" && site == "same-origin"
			if (origin != "" && origin != "http://"+r.Host) || (site != "" && site != "same-origin") || (!image && r.Header.Get("X-JW-Study") != "1") {
				http.Error(w, "Acesso local protegido", 403)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(data)
}
func unavailable(w http.ResponseWriter, err error) {
	log.Printf("Publicação: %v", err)
	http.Error(w, "Conteúdo indisponível. Confira a conexão ou a edição escolhida.", http.StatusBadGateway)
}
