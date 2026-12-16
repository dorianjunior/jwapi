package helpers

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var datadir string

func SetDataDir(dir string) { datadir = dir }
func GetDataDir() string {
	if datadir != "" {
		return datadir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	return filepath.Join(home, "LibJWgo")
}
func Mkdir(dir string) error { return os.MkdirAll(dir, 0700) }

// Unzip confines extraction to a fresh directory, including in the presence of symlinks.
func Unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	if len(r.File) > 12000 {
		return errors.New("muitos arquivos no EPUB")
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	remaining := int64(512 << 20)
	for _, f := range r.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) || strings.Contains(f.Name, "\\") {
			return errors.New("caminho inválido no EPUB")
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || f.UncompressedSize64 > 64<<20 || f.UncompressedSize64 > uint64(remaining) {
			return errors.New("entrada inválida no EPUB")
		}
		if err = root.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		if err = extract(root, name, f); err != nil {
			return err
		}
		remaining -= int64(f.UncompressedSize64)
	}
	return nil
}

func extract(root *os.Root, name string, z *zip.File) error {
	input, err := z.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	out, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(input, int64(z.UncompressedSize64)+1))
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if n != int64(z.UncompressedSize64) {
		return errors.New("tamanho incorreto no EPUB")
	}
	return closeErr
}
