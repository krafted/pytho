package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/comments"
	"app/handlers/legal"
	"app/handlers/passwords"
	"app/handlers/pens"
	"app/handlers/registrations"
	"app/handlers/search"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sociallogin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/terms", legal.Terms).Name("terms.show")
	route.Get("/privacy", legal.Privacy).Name("privacy.show")
	route.Get("/search", search.Index).Name("search.index")
	route.Get("/profile-photos/{user}", settings.ShowPhoto).Name("profile-photos.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).Name("password.email")
		route.Get("/oauth/{provider}", sociallogin.Redirect).Name("oauth.redirect")
		route.Get("/oauth/{provider}/callback", sociallogin.Callback).Name("oauth.callback")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/settings/profile", settings.Profile).Name("settings.profile.show")
		route.Get("/settings/security", settings.Security).Name("settings.security.show")
		route.Get("/settings/social", settings.Social).Name("settings.social.show")
		route.Get("/settings/advanced", settings.Advanced).Name("settings.advanced.show")
		route.Put("/user/profile-information", settings.UpdateProfile).Name("user-profile-information.update")
		route.Put("/user/password", settings.UpdatePassword).Name("user-password.update")
		route.Delete("/user/profile-photo", settings.DeletePhoto).Name("current-user-photo.destroy")
		route.Delete("/user", settings.Destroy).Name("current-user.destroy")

		route.Post("/", pens.Store).Name("pen.store")
		route.Put("/{pen}", pens.Update).Name("pen.update")
		route.Delete("/{pen}", pens.Destroy).Name("pen.destroy")
		route.Post("/{pen}/comments", comments.Store).Name("pen.comments.store")
		route.Delete("/{pen}/comments/{comment}", comments.Destroy).Name("pen.comments.destroy")
	})

	// Pens live at /{slug} and profiles at /@username, which a route can't
	// express as a partial segment, so the fallback hands both to pens.Show
	// after public/ files have had their chance...
	route.Get("/", pens.Show).Name("pen.show")
	route.Get("/{pen}", pens.Show)
	route.Fallback(pens.Show)
}
