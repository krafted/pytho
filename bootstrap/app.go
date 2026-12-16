package bootstrap

import (
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if hosts := vercelHosts(); len(hosts) > 0 {
				m.Replace(middleware.TrustHosts{Hosts: hosts})
			}
			if os.Getenv("VERCEL") != "" {
				// Vercel terminates TLS and forwards over HTTP, so trust its
				// X-Forwarded-Proto; otherwise redirects point at http:// and
				// browsers block them as mixed content (e.g. saving while logged out).
				m.Proxies = []string{"*"}
			}
			m.Web.Append(auth.Session[models.User]{Username: "username"})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Searchable: []any{models.Pen{}, models.User{}},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// share mirrors the props the Vue pages read from Jetstream and Socialstream...
func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	return inertia.Props{
		"appUrl": config.From(r).App.URL,
		"status": r.Session().Get("status"),
		"user":   sharedUser(user),
		"jetstream": map[string]any{
			"canCreateTeams":                   false,
			"canManageTwoFactorAuthentication": false,
			"canUpdatePassword":                true,
			"canUpdateProfileInformation":      true,
			"flash":                            map[string]any{},
			"hasAccountDeletionFeatures":       false,
			"hasApiFeatures":                   false,
			"hasTermsAndPrivacyPolicyFeature":  true,
			"hasTeamFeatures":                  false,
			"managesProfilePhotos":             true,
		},
		"socialstream": map[string]any{
			"show":              os.Getenv("GITHUB_CLIENT_ID") != "",
			"providers":         []string{"github"},
			"hasPassword":       user != nil && user.HasPassword(),
			"canRemoveAccounts": false,
			"connectedAccounts": []any{},
		},
	}, nil
}

func sharedUser(user *models.User) any {
	if user == nil {
		return nil
	}

	shared := user.Public()
	shared["email"] = user.Email
	shared["two_factor_enabled"] = false
	shared["profile_photo_path"] = user.ProfilePhotoPath

	return shared
}

// vercelHosts lists the hosts a Vercel deployment answers on: its own URL,
// its branch URL, the project's production URL, and the custom domain.
func vercelHosts() []string {
	var hosts []string
	for _, key := range []string{"VERCEL_PROJECT_PRODUCTION_URL", "VERCEL_URL", "VERCEL_BRANCH_URL"} {
		if host := os.Getenv(key); host != "" {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) > 0 {
		// The production custom domain and its www alias.
		// pytho-go.vercel.app is listed because VERCEL_PROJECT_PRODUCTION_URL
		// becomes the custom domain once one is attached.
		hosts = append(hosts, "pytho.app", "www.pytho.app", "pytho-go.vercel.app")
	}
	return hosts
}
