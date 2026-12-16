//go:build vercel

package main

import _ "embed"

// Vercel serves public/ from its CDN and doesn't ship it with the function,
// so the Vercel build embeds the Vite manifest the views need to load assets.
//
//go:embed public/build/manifest.json
var vercelViteManifest []byte

func init() {
	viteManifest = vercelViteManifest
}
