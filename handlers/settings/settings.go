package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"context"

	"app/models"
)

func Profile(r *web.Request) *web.Response {
	return inertia.Render("Settings/Profile/Show", nil)
}

func Security(r *web.Request) *web.Response {
	return inertia.Render("Settings/Security/Show", nil)
}

func Social(r *web.Request) *web.Response {
	return inertia.Render("Settings/Social/Show", nil)
}

func Advanced(r *web.Request) *web.Response {
	return inertia.Render("Settings/Advanced/Show", inertia.Props{"sessions": []any{}})
}

type ProfileForm struct {
	Name     string      `json:"name"`
	Username string      `json:"username"`
	Email    string      `json:"email" transform:"lowercase"`
	Photo    *web.Upload `json:"photo"`
}

func UpdateProfile(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var form ProfileForm
	err := r.ValidateInInto("updateProfileInformation", &form,
		rule.Field(&form.Name, rule.Required, rule.Max(255)),
		rule.Field(&form.Username, rule.Required, rule.AlphaDash, rule.Max(20), model.Unique[models.User]().Ignore(user)),
		rule.Field(&form.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(user)),
		rule.Field(&form.Photo, rule.Image, rule.Max(1024)),
	)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "username": form.Username, "email": form.Email}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if form.Photo != nil {
		if err := storePhoto(r, user, form.Photo); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

type DeleteAccountForm struct {
	Password string `json:"password"`
}

// Destroy deletes the signed-in user's account the way Jetstream's
// CurrentUserController does: confirm the current password, delete the user
// (their pens, comments on those pens, and profile photo cascade), log out,
// and send the browser home...
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var form DeleteAccountForm
	err := r.ValidateInto(&form, rule.Field(&form.Password, auth.CurrentPassword))
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("sessions").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
		// Comments this user left on other people's pens cascade with the user,
		// as do their pens and the comments on them...
		return model.Delete(ctx, user)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return inertia.Location("/")
}

type PasswordForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func UpdatePassword(r *web.Request) *web.Response {
	var form PasswordForm
	if err := r.ValidateInInto("updatePassword", &form); err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
