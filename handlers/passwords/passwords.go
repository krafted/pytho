package passwords

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", nil)
}

func Store(r *web.Request) *web.Response {
	r.Session().Flash("status", "Password reset emails aren't set up yet.")

	return web.Back()
}
