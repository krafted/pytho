package models

import "time"

type ProfilePhoto struct {
	UserID      int64     `json:"user_id"`
	ContentType string    `json:"content_type"`
	Contents    []byte    `json:"-"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}
