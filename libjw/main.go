package libjw

import (
	"crypto/md5"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"github.com/dorianjunior/jwapi/libjw/structs"
)

var LanguageCode = regexp.MustCompile("^[A-Z0-9-]{1,12}$")
var PubCode = regexp.MustCompile("^[a-zA-Z0-9-]{1,48}$")
var issueCode = regexp.MustCompile("^[0-9]{4,8}$")
var downloadLock sync.Mutex

func GetLanguages() structs.Languages { return jwhttp.SiteLanguages("en") }

func ValidEdition(pub, lang, issue string) bool {
	return PubCode.MatchString(pub) && LanguageCode.MatchString(lang) && (issue == "" || issueCode.MatchString(issue))
}

// GetPublication never uses paths supplied by a cached config or the provider.
func GetPublication(publication, language, format, issue string) (pub structs.PublicationV2, err error) {
	if !ValidEdition(publication, language, issue) || format != "EPUB" {
		return pub, errors.New("publicação inválida")
	}
	edition := issue
	if edition == "" {
		edition = "root"
	}
	pub.Path = "/data/publications/" + publication + "/" + edition + "/" + language + "/"
	pub.Format = format
	pub.URI = "api/publications/" + publication
	if issue != "" {
		pub.URI += "_" + issue
	}
	pub.URI += "/"
	dir := filepath.Join(helpers.GetDataDir(), pub.Path)
	downloadLock.Lock()
	defer downloadLock.Unlock()
	if b, e := os.ReadFile(filepath.Join(dir, "config.json")); e == nil {
		var cached structs.PublicationV2
		if json.Unmarshal(b, &cached) == nil {
			pub.Title = cached.Title
			return pub, nil
		}
	}
	info, _ := jwhttp.ApisPubMediaGETPUBMEDIALINKS(language, publication, format, issue)
	files := info.Files[language][format]
	if len(files) == 0 {
		return pub, errors.New("EPUB indisponível neste idioma ou edição")
	}
	file := files[0]
	pub.Title = html.UnescapeString(file.Title)
	if err = helpers.Mkdir(filepath.Dir(dir)); err != nil {
		return pub, err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".epub-")
	if err != nil {
		return pub, err
	}
	defer os.RemoveAll(tmp)
	archive, err := os.CreateTemp(tmp, "download-")
	if err != nil {
		return pub, err
	}
	// The provider supplies MD5 only as a transport corruption check. HTTPS authenticates the source.
	sum := md5.New()
	err = jwhttp.Download(file.File.URL, io.MultiWriter(archive, sum), 192<<20)
	closeErr := archive.Close()
	if err != nil {
		return pub, err
	}
	if closeErr != nil {
		return pub, closeErr
	}
	if file.File.Checksum != "" && !strings.EqualFold(file.File.Checksum, fmt.Sprintf("%x", sum.Sum(nil))) {
		return pub, errors.New("EPUB corrompido")
	}
	content := filepath.Join(tmp, "book")
	if err = helpers.Mkdir(content); err != nil {
		return pub, err
	}
	if err = helpers.Unzip(archive.Name(), content); err != nil {
		return pub, err
	}
	if _, err = DecodeContentOpf(filepath.Join(content, "OEBPS", "content.opf")); err != nil {
		return pub, err
	}
	metadata, err := json.Marshal(pub)
	if err != nil {
		return pub, err
	}
	if err = os.WriteFile(filepath.Join(content, "config.json"), metadata, 0600); err != nil {
		return pub, err
	}
	return pub, os.Rename(content, dir)
}

func decodeXML(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return xml.NewDecoder(io.LimitReader(f, 8<<20)).Decode(v)
}
func DecodeContentOpf(path string) (p structs.EPUBContentOpf, err error) {
	err = decodeXML(path, &p)
	return
}
func DecodeContentToc(path string) (p structs.EPUBTocNcx, err error) {
	err = decodeXML(path, &p)
	return
}
