package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Terms    bool   `json:"terms"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Username, rule.Required, rule.AlphaDash, rule.Max(20), model.Unique[models.User]()),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.Terms, rule.Accepted),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", nil)
}

// Store creates the account and logs it in. Mail isn't set up, so the address
// is treated as verified rather than leaving the user unable to save pens...
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user := models.User{
		Name:            form.Name,
		Username:        form.Username,
		Email:           form.Email,
		Password:        &hashed,
		EmailVerifiedAt: &now,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
