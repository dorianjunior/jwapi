package webui

import (
	"io"
	"net/http"
	"regexp"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw"
)

var allowedKey = regexp.MustCompile("^(lang|highlight-colors|recent|highlights:[a-zA-Z0-9._:/-]{1,256}|note:[a-zA-Z0-9._:/-]{1,256})$")

func apiDBget(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !allowedKey.MatchString(key) {
		http.Error(w, "Chave inválida", 400)
		return
	}
	respond(w, string(helpers.Get(key)))
}
func apiDBset(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<10))
	if err != nil {
		http.Error(w, "Conteúdo muito grande", 413)
		return
	}
	if !allowedKey.MatchString(key) || (key == "lang" && !libjw.LanguageCode.Match(value)) {
		http.Error(w, "Valor inválido", 400)
		return
	}
	if err = helpers.Set(key, value); err != nil {
		http.Error(w, "Erro ao salvar", 500)
		return
	}
	w.WriteHeader(204)
}
