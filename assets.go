package main

import (
	"bytes"
	"embed"
	"fmt"
	"net/http"
	"strings"
)

//go:embed assets
var assetsFS embed.FS

// Assets contains project assets.
var Assets = http.FS(assetsFS)

// indexJsInject rewrites the dropzone cap inside the embedded web UI so the
// --max-filesize flag reaches the browser (dropzone enforces the cap client-side).
func indexJsInject(next http.Handler) http.Handler {
	data, err := assetsFS.ReadFile("assets/js/index.js")
	if err != nil {
		panic(err) // embedded at build time; a missing file is a build bug
	}
	patched := bytes.Replace(data, []byte("maxFilesize: 10240"), []byte(fmt.Sprintf("maxFilesize: %d", gcfg.MaxFilesize)), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// StripPrefix("/-/") may leave a relative path (no leading slash), which
		// http.FileServer re-adds internally — normalize here so the check below works.
		upath := r.URL.Path
		if !strings.HasPrefix(upath, "/") {
			upath = "/" + upath
		}
		if upath != "/assets/js/index.js" {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(patched)
	})
}
