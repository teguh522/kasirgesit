package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func site() fstest.MapFS {
	return fstest.MapFS{
		"index.html":           {Data: []byte("<html>app</html>")},
		"sw.js":                {Data: []byte("// sw")},
		"assets/app-abc123.js": {Data: []byte("console.log(1)")},
		"icon-192.png":         {Data: []byte("png")},
	}
}

func get(h http.Handler, method, p string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, p, nil))
	return rec
}

func TestHandler_ServesFilesWithCacheRules(t *testing.T) {
	h := Handler(site())
	if r := get(h, "GET", "/assets/app-abc123.js"); r.Code != 200 || r.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("asset berhash: %d %q", r.Code, r.Header().Get("Cache-Control"))
	}
	for _, p := range []string{"/sw.js", "/icon-192.png", "/"} {
		r := get(h, "GET", p)
		if r.Code != 200 || r.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s: %d %q (service worker dan index harus no-cache)", p, r.Code, r.Header().Get("Cache-Control"))
		}
	}
	if r := get(h, "GET", "/"); !strings.Contains(r.Body.String(), "app") {
		t.Fatalf("index: %q", r.Body.String())
	}
}

func TestHandler_SPAFallbackOnlyWithoutExtension(t *testing.T) {
	h := Handler(site())
	for _, p := range []string{"/produk", "/laporan", "/pengaturan/", "/a/b/c"} {
		if r := get(h, "GET", p); r.Code != 200 || !strings.Contains(r.Body.String(), "app") {
			t.Fatalf("%s harus kembali ke index.html: %d", p, r.Code)
		}
	}
	for _, p := range []string{"/hilang.js", "/assets/tidak-ada.css", "/x.png"} {
		if r := get(h, "GET", p); r.Code != 404 {
			t.Fatalf("%s harus 404, got %d", p, r.Code)
		}
	}
}

func TestHandler_PathTraversalAndMethods(t *testing.T) {
	h := Handler(site())
	for _, p := range []string{"/../etc/passwd", "/..%2f..%2fetc/passwd", "/assets/../../x"} {
		r := get(h, "GET", p)
		if r.Code != 200 && r.Code != 404 && r.Code != 400 && r.Code != 301 {
			t.Fatalf("%s: %d", p, r.Code)
		}
		if strings.Contains(r.Body.String(), "root:") {
			t.Fatalf("%s membocorkan berkas", p)
		}
	}
	if r := get(h, "POST", "/"); r.Code != 405 {
		t.Fatalf("POST harus 405, got %d", r.Code)
	}
	if r := get(h, "HEAD", "/"); r.Code != 200 {
		t.Fatalf("HEAD: %d", r.Code)
	}
}

func TestHandler_WithoutFrontendExplainsItself(t *testing.T) {
	r := get(Handler(fstest.MapFS{}), "GET", "/")
	if r.Code != 404 || !strings.Contains(r.Body.String(), "Frontend belum disertakan") {
		t.Fatalf("%d %q", r.Code, r.Body.String())
	}
}

func TestEmbeddedBuilds(t *testing.T) {
	// Folder dist ada (minimal .gitkeep) sehingga go build tidak pernah gagal karena embed.
	if Embedded() == nil {
		t.Fatal("Embedded nil")
	}
}
