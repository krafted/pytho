package profiles

import (
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/ago"
)

func Show(r *web.Request, username, visibility string) *web.Response {
	if !slices.Contains(models.Visibilities, visibility) {
		return web.Abort(http.StatusNotFound)
	}

	profile, err := model.Query[models.User]().WhereEq("username", username).First(r)
	if err != nil {
		return web.Fail(err)
	}

	viewer := models.CurrentUser(r)
	isOwner := viewer != nil && viewer.ID == profile.ID
	if visibility != "public" && !isOwner {
		return web.Abort(http.StatusForbidden)
	}

	pens, err := model.Query[models.Pen]().WhereEq("user_id", profile.ID).Latest("updated_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[string]int{"private": 0, "public": 0, "unlisted": 0}
	listed := []map[string]any{}
	activity := []map[string]any{}
	for _, pen := range pens {
		counts[pen.Visibility]++

		if pen.Visibility == visibility {
			listed = append(listed, map[string]any{
				"title":       pen.Title,
				"slug":        pen.Slug,
				"description": pen.Description,
				"updated_at":  ago.Human(pen.UpdatedAt),
			})
		}

		if len(activity) < 5 && (isOwner || pen.Visibility == "public") {
			activity = append(activity, activityFor(pen))
		}
	}

	return inertia.Render("Profile", inertia.Props{
		"activity": activity,
		"counts":   counts,
		"pens":     listed,
		"profile":  profile.Public(),
	})
}

// activityFor stands in for the old activity log, which recorded pen creates and updates...
func activityFor(pen models.Pen) map[string]any {
	method := "Updated"
	if pen.UpdatedAt.Sub(pen.CreatedAt).Abs() < 2e9 {
		method = "Created"
	}

	return map[string]any{
		"id":      pen.ID,
		"method":  method,
		"type":    "pen",
		"subject": map[string]any{"id": pen.ID, "title": pen.Title, "slug": pen.Slug, "visibility": pen.Visibility},
		"at":      ago.Short(pen.UpdatedAt),
	}
}
