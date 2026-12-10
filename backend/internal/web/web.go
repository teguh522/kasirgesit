// Package web menyajikan frontend (PWA) yang tertanam di binary. Lihat backend/doc/deployment.md.
//
// Isi folder dist/ berasal dari `npm run build` (dicopy saat build image atau manual) dan tidak
// di-commit; hanya .gitkeep yang ada di repositori agar `go build` tetap jalan tanpa frontend.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embedded embed.FS

// Embedded mengembalikan isi dist/ yang tertanam.
func Embedded() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err) // dist/ selalu ada (go:embed gagal saat kompilasi bila tidak)
	}
	return sub
}

// Handler menyajikan fsys:
//   - berkas yang ada disajikan apa adanya; assets/* (nama berhash) di-cache setahun, sisanya no-cache
//     agar service worker dan index.html selalu segar setelah rilis;
//   - jalur tanpa ekstensi yang tidak ada kembali ke index.html (navigasi SPA);
//   - jalur beralur ekstensi yang tidak ada = 404.
func Handler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Metode tidak didukung.", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if info, err := fs.Stat(fsys, name); err != nil || info.IsDir() {
			if name != "index.html" && path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
			name = "index.html" // jalur SPA
		}
		if _, err := fs.Stat(fsys, name); err != nil {
			http.Error(w, "Frontend belum disertakan pada build ini. Bangun frontend lalu salin ke backend/internal/web/dist (lihat doc/deployment.md).", http.StatusNotFound)
			return
		}

		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFileFS(w, r, fsys, name)
	})
}
