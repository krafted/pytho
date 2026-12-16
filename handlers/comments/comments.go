package comments

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CommentForm struct {
	Body       string         `json:"body"`
	Properties map[string]any `json:"properties"`
}

func (f *CommentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required))
}

func Store(r *web.Request) *web.Response {
	pen, err := model.Query[models.Pen]().WhereEq("slug", r.PathValue("pen")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if !pen.CanView(models.CurrentUser(r)) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[CommentForm]()
	if err != nil {
		return web.Fail(err)
	}

	comment := models.Comment{
		UserID:     models.CurrentUser(r).ID,
		PenID:      pen.ID,
		Body:       form.Body,
		Properties: db.JSON[map[string]any]{V: form.Properties},
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/" + pen.Slug)
}

func Destroy(r *web.Request) *web.Response {
	pen, err := model.Query[models.Pen]().WhereEq("slug", r.PathValue("pen")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	comment, err := model.Query[models.Comment]().WhereEq("pen_id", pen.ID).WhereEq("id", r.PathValue("comment")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if !comment.CanDelete(models.CurrentUser(r), pen) {
		return web.Abort(http.StatusForbidden)
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/" + pen.Slug)
}
