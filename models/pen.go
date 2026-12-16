package models

import "time"

var Visibilities = []string{"public", "private", "unlisted"}

type Pen struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id" search:"filterable"`
	Slug        string    `json:"slug"`
	Title       *string   `json:"title" search:"text"`
	Content     string    `json:"content" search:"text"`
	Description *string   `json:"description" search:"text"`
	Visibility  string    `json:"visibility" search:"filterable"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Pen) RouteKeyName() string { return "slug" }

func (p Pen) CanView(user *User) bool {
	return p.IsOwnedBy(user) || p.Visibility == "public" || p.Visibility == "unlisted"
}

func (p Pen) IsOwnedBy(user *User) bool {
	return user != nil && user.ID == p.UserID
}

func (p Pen) TitleText() string {
	if p.Title == nil {
		return ""
	}

	return *p.Title
}

func (p Pen) DescriptionText() string {
	if p.Description == nil {
		return ""
	}

	return *p.Description
}
