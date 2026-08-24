package console

import (
	"embed"
	"net/http"
)

//go:embed html/*.html
var pagesFS embed.FS

func (c *Console) pageHandler(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := pagesFS.ReadFile("html/" + name)
		if err != nil {
			http.Error(w, "page not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	}
}
