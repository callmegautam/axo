package share

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGuardNeedsToken(t *testing.T) {
	handler := guard("secret", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	status := func(path string) int {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder.Code
	}
	if status("/") != http.StatusNotFound || status("/secret") != http.StatusOK {
		t.Error("token is not enforced")
	}
	for range requestsPerWindow {
		status("/")
	}
	if status("/secret") != http.StatusTooManyRequests {
		t.Error("not rate limited")
	}
}

func TestUploadKeepsInsideFolder(t *testing.T) {
	folder := t.TempDir()
	handler := uploadHandler(folder, 1<<20, io.Discard)
	for range 2 {
		body := &bytes.Buffer{}
		form := multipart.NewWriter(body)
		part, err := form.CreateFormFile("file", "../../note.txt")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(part, "hi")
		form.Close()
		request := httptest.NewRequest(http.MethodPost, "/", body)
		request.Header.Set("Content-Type", form.FormDataContentType())
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
	for _, name := range []string{"note.txt", "note-2.txt"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Error(err)
		}
	}
}
