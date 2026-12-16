package legal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/resources"
)

func Terms(r *web.Request) *web.Response {
	return inertia.Render("TermsOfService", inertia.Props{"terms": resources.Legal("terms")})
}

func Privacy(r *web.Request) *web.Response {
	return inertia.Render("PrivacyPolicy", inertia.Props{"policy": resources.Legal("privacy")})
}
