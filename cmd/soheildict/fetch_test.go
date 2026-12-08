package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// A source gone from its address is taken from a release's sources archive, as packSources writes it.
func TestFromArchive(t *testing.T) {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	w := tar.NewWriter(gz)
	for name, body := range map[string]string{"SOURCES.txt": "list", "a.jsonl": "the source"} {
		w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))})
		w.Write([]byte(body))
	}
	w.Close()
	gz.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { rw.Write(b.Bytes()) }))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "a.jsonl")
	if err := fromArchive(srv.URL, "a.jsonl", path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "the source" {
		t.Errorf("got %q", got)
	}
	if err := fromArchive(srv.URL, "b.jsonl", path+"2"); err == nil {
		t.Error("a file not in the archive: no error")
	}
}
