//go:build vercel

package main

import (
	"embed"
	"io/fs"
)

// Vercel serves public/ from its CDN, but only the files in the git checkout:
// public/build is gitignored and built during the Vercel build, so its files
// never reach the CDN. The Vercel build embeds the whole Vite build instead,
// and prepareBasePath writes it into the writable public directory the
// server serves static files from.
//
//go:embed all:public/build
var vercelBuild embed.FS

func init() {
	viteBuild = vercelBuild
	manifest, err := fs.ReadFile(vercelBuild, "public/build/manifest.json")
	if err == nil {
		viteManifest = manifest
	}
}
