package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

//go:embed legal
var legal embed.FS

var Views, _ = fs.Sub(files, "views")

// Legal returns the pre-rendered HTML of a legal page, such as "terms"...
func Legal(name string) string {
	html, _ := legal.ReadFile("legal/" + name + ".html")

	return string(html)
}
