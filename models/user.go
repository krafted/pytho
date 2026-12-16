package models

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
)

type User struct {
	ID               int64            `json:"id"`
	Name             string           `json:"name" search:"text"`
	Username         string           `json:"username" search:"text"`
	Email            string           `json:"-"`
	EmailVerifiedAt  *time.Time       `json:"-"`
	Password         *string          `json:"-"`
	RememberToken    *string          `json:"-"`
	ProfilePhotoPath *string          `json:"-"`
	Provider         *social.Provider `json:"-"`
	ProviderID       *string          `json:"-"`
	CreatedAt        time.Time        `json:"-"`
	UpdatedAt        time.Time        `json:"-"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasPassword() bool {
	return u.Password != nil && *u.Password != ""
}

func (u User) ProfilePhotoURL() string {
	if u.ProfilePhotoPath != nil && *u.ProfilePhotoPath != "" {
		return "/profile-photos/" + strconv.FormatInt(u.ID, 10) + "?v=" + url.QueryEscape(*u.ProfilePhotoPath)
	}

	return "https://ui-avatars.com/api/?name=" + url.QueryEscape(u.Name) + "&color=FFFFFF&background=000000&size=512"
}

// Public is the shape other visitors may see, without the email address...
func (u User) Public() map[string]any {
	return map[string]any{
		"id":                u.ID,
		"name":              u.Name,
		"username":          u.Username,
		"profile_photo_url": u.ProfilePhotoURL(),
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
