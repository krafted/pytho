package models

import (
	"time"

	"go.laravel.com/db"
)

type Comment struct {
	ID         int64                   `json:"id"`
	UserID     int64                   `json:"user_id"`
	PenID      int64                   `json:"pen_id"`
	Body       string                  `json:"body"`
	Properties db.JSON[map[string]any] `json:"properties"`
	CreatedAt  time.Time               `json:"created_at"`
	UpdatedAt  time.Time               `json:"updated_at"`
}

func (c Comment) CanDelete(user *User, pen Pen) bool {
	return user != nil && (user.ID == c.UserID || user.ID == pen.UserID)
}

// Line is the editor line the comment is anchored to...
func (c Comment) Line() int {
	coords, _ := c.Properties.V["coords"].([]any)
	if len(coords) == 0 {
		return 0
	}

	first, _ := coords[0].(map[string]any)
	line, _ := first["line"].(float64)

	return int(line)
}
