package webui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandlerServesAssetContentTypesAndSPAFallback(t *testing.T) {
	handler := handlerForFS(fstest.MapFS{
		"index.html":     &fstest.MapFile{Data: []byte("<!doctype html><html></html>")},
		"assets/app.js":  &fstest.MapFile{Data: []byte("console.log('demo');")},
		"assets/app.css": &fstest.MapFile{Data: []byte("body { color: red; }")},
	})

	for _, tc := range []struct {
		path        string
		wantCode    int
		wantType    string
		wantSnippet string
	}{
		{path: "/", wantCode: http.StatusOK, wantType: "text/html; charset=utf-8", wantSnippet: "<!doctype html>"},
		{path: "/assets/app.js", wantCode: http.StatusOK, wantType: mimeType(".js"), wantSnippet: "console.log"},
		{path: "/assets/app.css", wantCode: http.StatusOK, wantType: mimeType(".css"), wantSnippet: "color: red"},
		{path: "/topology/nodes/demo-1", wantCode: http.StatusOK, wantType: "text/html; charset=utf-8", wantSnippet: "<!doctype html>"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.wantCode {
				t.Fatalf("status=%d, want %d", rec.Code, tc.wantCode)
			}
			if got := rec.Header().Get("Content-Type"); got != tc.wantType {
				t.Fatalf("content-type=%q, want %q", got, tc.wantType)
			}
			if body := rec.Body.String(); !strings.Contains(body, tc.wantSnippet) {
				t.Fatalf("body=%q missing %q", body, tc.wantSnippet)
			}
		})
	}
}

func TestHandlerRejectsMissingIndex(t *testing.T) {
	handler := handlerForFS(fstest.MapFS{
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('demo');")},
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/topology", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want %d", rec.Code, http.StatusNotFound)
	}
}

func handlerForFS(files fs.FS) http.Handler {
	return serve(files)
}
