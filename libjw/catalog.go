package libjw

import (
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw/jwhttp"
	"github.com/dorianjunior/jwapi/libjw/structs"
	_ "github.com/mattn/go-sqlite3"
)

var catalogLock sync.Mutex
var uuid = regexp.MustCompile("^[a-f0-9-]{36}$")

func catalogPath() string { return filepath.Join(helpers.GetDataDir(), "raw", "catalog.db") }

func openCatalog(path string) (*sql.DB, error) {
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=ro&immutable=1&_query_only=1"}
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	var name string
	if err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='Publication'").Scan(&name); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Refresh atomically, keeping the last known working catalog available offline.
func GetCatalog(force bool) error {
	catalogLock.Lock()
	defer catalogLock.Unlock()
	target := catalogPath()
	dir := filepath.Dir(target)
	if err := helpers.Mkdir(dir); err != nil {
		return err
	}
	fi, err := os.Stat(target)
	if err == nil && !force && time.Since(fi.ModTime()) < 24*time.Hour {
		return nil
	}
	id := jwhttp.CatalogsPublicationsV4Manifest().Current
	if !uuid.MatchString(id) {
		return errors.New("catálogo indisponível")
	}
	if fi != nil && id == string(helpers.Get("catalog_version")) {
		return os.Chtimes(target, time.Now(), time.Now())
	}
	gz, err := os.CreateTemp(dir, "catalog-*.gz")
	if err != nil {
		return err
	}
	defer os.Remove(gz.Name())
	defer gz.Close()
	if err = jwhttp.Download("https://app.jw-cdn.org/catalogs/publications/v4/"+id+"/catalog.db.gz", gz, 128<<20); err != nil {
		return err
	}
	if _, err = gz.Seek(0, 0); err != nil {
		return err
	}
	reader, err := gzip.NewReader(gz)
	if err != nil {
		return err
	}
	defer reader.Close()
	tmp, err := os.CreateTemp(dir, "catalog-*.db")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	const limit = 512 << 20
	n, err := io.Copy(tmp, io.LimitReader(reader, limit+1))
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n > limit {
		return errors.New("catálogo muito grande")
	}
	db, err := openCatalog(tmp.Name())
	if err != nil {
		return err
	}
	db.Close()
	if err = os.Rename(tmp.Name(), target); err != nil {
		return err
	}
	return helpers.Set("catalog_version", []byte(id))
}

func Catalog(language int) ([]structs.DBPublication, error) {
	db, err := openCatalog(catalogPath())
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT MepsLanguageId, KeySymbol, Title, coalesce(IssueTitle,''), IssueTagNumber,
 PublicationTypeId, Year, ShortTitle
 FROM Publication WHERE (?=-1 OR MepsLanguageId=?) AND KeySymbol IS NOT NULL
 ORDER BY Year DESC, IssueTagNumber DESC, Title LIMIT 150000`, language, language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []structs.DBPublication
	for rows.Next() {
		var p structs.DBPublication
		if err := rows.Scan(&p.MepsLanguageID, &p.KeySymbol, &p.Title, &p.IssueTitle, &p.IssueTagNumber,
			&p.PublicationTypeID, &p.Year, &p.ShortTitle); err != nil {
			return nil, fmt.Errorf("catálogo: %w", err)
		}
		if PubCode.MatchString(p.KeySymbol) {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}
