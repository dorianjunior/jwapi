package helpers

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	for _, name := range []string{"../outside", "/absolute", "OEBPS/book.xhtml"} {
		dir := t.TempDir()
		f, err := os.CreateTemp(dir, "*.zip")
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		file, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		file.Write([]byte("book"))
		z.Close()
		f.Close()
		dest := filepath.Join(dir, "extract")
		os.Mkdir(dest, 0700)
		err = Unzip(f.Name(), dest)
		if name != "OEBPS/book.xhtml" {
			if err == nil {
				t.Fatal("unsafe entry accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filepath.Join(dest, name))
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("unexpected file permissions")
		}
	}
}
