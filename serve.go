package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func serve(opts buildOptions, stdout io.Writer) error {
	if err := build(opts); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", opts.Addr)
	if err != nil {
		return fmt.Errorf("start preview: %w", err)
	}
	defer listener.Close()
	fmt.Fprintf(stdout, "Preview: http://%s\nRebuild in another terminal, then refresh. Ctrl+C to stop.\n", listener.Addr())
	server := &http.Server{
		Handler:           previewHandler(opts.OutputDir),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.Serve(listener)
}

func previewHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		for _, part := range strings.Split(clean, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
		info, err := os.Stat(target)
		if err == nil && info.IsDir() {
			_, err = os.Stat(filepath.Join(target, "index.html"))
		}
		// No directory listings, and no stale browser cache during preview.
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
}
