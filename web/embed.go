// Package web exposes the compiled Vue frontend.
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var assets embed.FS

// Dist returns the embedded frontend rooted at its index.html.
func Dist() (fs.FS, error) {
	return fs.Sub(assets, "dist")
}
