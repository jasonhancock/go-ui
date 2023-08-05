package ui

import (
	"embed"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Assets plumbs the assets into the router.
func Assets(r chi.Router, fs embed.FS) {
	r.Mount("/assets", http.StripPrefix("/assets/", http.FileServer(http.FS(fs))))
}
