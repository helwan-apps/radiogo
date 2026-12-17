// Package web embeds the static front-end so the binary is fully self-contained.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var assets embed.FS

// Static returns the front-end files rooted at static/.
func Static() fs.FS {
	sub, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err) // only possible if the embed pattern above is wrong
	}
	return sub
}
