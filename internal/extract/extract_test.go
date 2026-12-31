package extract

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func writeZip(t *testing.T, path, name string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	entry, err := archive.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(entry, "hi"); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExtractZip(t *testing.T) {
	t.Chdir(t.TempDir())
	writeZip(t, "a.zip", "folder/file.txt")
	if _, err := Extract("a.zip", ""); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join("a", "folder", "file.txt")); string(data) != "hi" {
		t.Errorf("got %q", data)
	}
	if _, err := Extract("a.zip", ""); err == nil {
		t.Error("overwrote an existing folder")
	}
}

func TestExtractRefusesEscape(t *testing.T) {
	t.Chdir(t.TempDir())
	writeZip(t, "bad.zip", "../escaped.txt")
	if _, err := Extract("bad.zip", ""); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat("escaped.txt"); err == nil {
		t.Error("wrote outside the folder")
	}
}

func TestExtractRefusesOutsideLink(t *testing.T) {
	t.Chdir(t.TempDir())
	file, err := os.Create("bad.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	header := &tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "../.."}
	if err := archive.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	archive.Close()
	compressed.Close()
	file.Close()
	if _, err := Extract("bad.tar.gz", ""); err == nil {
		t.Fatal("expected an error")
	}
}
