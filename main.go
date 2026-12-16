package main

import (
	"io/fs"
	"os"
	"path/filepath"

	laravel "go.laravel.com"

	"app/bootstrap"
)

// viteManifest holds the Vite build manifest in Vercel builds; see
// vercel_manifest.go.
var viteManifest []byte

// viteBuild holds the whole Vite build in Vercel builds; see
// vercel_manifest.go.
var viteBuild fs.FS

func main() {
	if os.Getenv("VERCEL") != "" && len(os.Args) == 1 {
		runOnVercel()
		return
	}

	laravel.Run(bootstrap.Options())
}

// runOnVercel adapts the server to Vercel's Go runtime: it listens on PORT,
// keeps state that must survive between requests out of the read-only
// filesystem, and migrates the instance's database before serving. The
// default SQLite database lives in /tmp, so each instance starts empty; set
// DATABASE_URL to a hosted database for data that persists.
func runOnVercel() {
	defaults := map[string]string{
		"APP_NAME":         "Pytho",
		"APP_BASE_PATH":    prepareBasePath(),
		"APP_ENV":          "production",
		"APP_DEBUG":        "false",
		"LOG_CHANNEL":      "stderr",
		"DATABASE_URL":     "sqlite:/tmp/pytho.sqlite",
		"SESSION_DRIVER":   "cookie",
		"CACHE_STORE":      "memory",
		"QUEUE_CONNECTION": "sync",
		"SERVER_HOST":      "0.0.0.0",
		"SERVER_PORT":      os.Getenv("PORT"),
		"APP_URL":          vercelURL(),
	}
	for key, value := range defaults {
		if os.Getenv(key) == "" && value != "" {
			_ = os.Setenv(key, value)
		}
	}

	program := os.Args[0]
	os.Args = []string{program, "migrate", "--force"}
	laravel.Run(bootstrap.Options())

	os.Args = []string{program}
	laravel.Run(bootstrap.Options())
}

func vercelURL() string {
	if host := os.Getenv("VERCEL_PROJECT_PRODUCTION_URL"); host != "" {
		return "https://" + host
	}
	if host := os.Getenv("VERCEL_URL"); host != "" {
		return "https://" + host
	}
	return ""
}

// prepareBasePath builds a writable application directory in /tmp holding
// the embedded Vite manifest and an empty storage directory.
func prepareBasePath() string {
	if len(viteManifest) == 0 {
		return ""
	}
	base := "/tmp/pytho"
	for _, dir := range []string{filepath.Join(base, "storage", "logs"), filepath.Join(base, "storage", "app")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return ""
		}
	}
	if viteBuild != nil {
		if err := extractBuild(viteBuild, base); err != nil {
			return ""
		}
		return base
	}
	build := filepath.Join(base, "public", "build")
	if err := os.MkdirAll(build, 0o755); err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(build, "manifest.json"), viteManifest, 0o644); err != nil {
		return ""
	}
	return base
}

// extractBuild writes the embedded Vite build under base, keeping its
// public/build paths.
func extractBuild(build fs.FS, base string) error {
	return fs.WalkDir(build, "public/build", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(base, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		contents, err := fs.ReadFile(build, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, contents, 0o644)
	})
}
