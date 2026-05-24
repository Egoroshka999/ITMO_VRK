package docs

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed assets/*
var content embed.FS

func Handler() http.Handler {
	assets, err := fs.Sub(content, "assets")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(assets))
}
