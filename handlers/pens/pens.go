package pens

import (
	"cmp"
	"crypto/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/profiles"
	"app/models"
	"app/support/ago"
)

var reservedSlugs = []string{"login", "register", "logout", "search", "settings", "terms", "privacy", "user", "oauth", "forgot-password", "build", "pyodide", "basthon-turtle", "pwa", "images", "up"}

type PenForm struct {
	Slug        string  `json:"slug"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Content     string  `json:"content"`
	Visibility  string  `json:"visibility"`
}

func (f *PenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Slug, rule.Required, rule.AlphaDash, rule.Max(255), rule.NotIn(reservedSlugs...)),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.Visibilities...)),
	)
}

type NewPen struct {
	PenForm
}

func (f *NewPen) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.Slug, rule.Required, rule.AlphaDash, rule.Max(30), rule.NotIn(reservedSlugs...), model.Unique[models.Pen]()),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.Visibilities...)),
	)
}

func Show(r *web.Request) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Abort(http.StatusNotFound)
	}

	slug := strings.TrimPrefix(r.URL.Path, "/")
	if isPublicFile(slug) {
		return web.File("public/" + slug)
	}
	if handle, ok := strings.CutPrefix(slug, "@"); ok {
		username, visibility, _ := strings.Cut(handle, "/")
		return profiles.Show(r, username, cmp.Or(visibility, "public"))
	}
	if strings.Contains(slug, "/") {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	if slug == "" && user == nil && !r.URL.Query().Has("try") {
		return inertia.Render("Landing", nil)
	}

	props := inertia.Props{"isCreator": false, "pen": nil, "comments": nil, "slug": newSlug(r)}
	if slug == "" {
		return inertia.Render("Pen", props)
	}

	pen, err := model.Query[models.Pen]().WhereEq("slug", slug).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if !pen.CanView(user) {
		return web.Abort(http.StatusForbidden)
	}

	creator, err := model.Find[models.User](r, pen.UserID)
	if err != nil {
		return web.Fail(err)
	}

	grouped, err := groupedComments(r, pen)
	if err != nil {
		return web.Fail(err)
	}

	props["isCreator"] = pen.IsOwnedBy(user)
	props["pen"] = map[string]any{
		"id":          pen.ID,
		"title":       pen.Title,
		"description": pen.Description,
		"content":     pen.Content,
		"slug":        pen.Slug,
		"visibility":  pen.Visibility,
		"creator":     map[string]any{"id": creator.ID, "name": creator.Name, "username": creator.Username},
	}
	props["comments"] = grouped

	return inertia.Render("Pen", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPen]()
	if err != nil {
		return web.Fail(err)
	}

	pen := models.Pen{
		UserID:      models.CurrentUser(r).ID,
		Slug:        form.Slug,
		Title:       form.Title,
		Description: form.Description,
		Content:     form.Content,
		Visibility:  form.Visibility,
	}
	if err := model.Create(r, &pen); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/" + pen.Slug)
}

func Update(r *web.Request) *web.Response {
	pen, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	var form PenForm
	err = r.ValidateInto(&form,
		rule.Field(&form.Content, rule.Required),
		rule.Field(&form.Slug, rule.Required, rule.AlphaDash, rule.Max(30), rule.NotIn(reservedSlugs...), model.Unique[models.Pen]().Ignore(pen)),
		rule.Field(&form.Visibility, rule.Required, rule.In(models.Visibilities...)),
	)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"slug":        form.Slug,
		"title":       form.Title,
		"description": form.Description,
		"content":     form.Content,
		"visibility":  form.Visibility,
	}
	if err := model.Update(r, &pen, values); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/" + form.Slug)
}

func Destroy(r *web.Request) *web.Response {
	pen, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &pen); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

var errForbidden = web.Errorf(http.StatusForbidden, "This action is unauthorized.")

func owned(r *web.Request) (models.Pen, error) {
	pen, err := model.Query[models.Pen]().WhereEq("slug", r.PathValue("pen")).First(r)
	if err != nil {
		return pen, err
	}
	if !pen.IsOwnedBy(models.CurrentUser(r)) {
		return pen, errForbidden
	}

	return pen, nil
}

func groupedComments(r *web.Request, pen models.Pen) (map[int][]map[string]any, error) {
	comments, err := model.Query[models.Comment]().WhereEq("pen_id", pen.ID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}

	authors := map[int64]models.User{}
	grouped := map[int][]map[string]any{}
	for _, comment := range comments {
		author, ok := authors[comment.UserID]
		if !ok {
			author, err = model.Find[models.User](r, comment.UserID)
			if err != nil {
				return nil, err
			}
			authors[comment.UserID] = author
		}

		grouped[comment.Line()] = append(grouped[comment.Line()], map[string]any{
			"id":         comment.ID,
			"body":       comment.Body,
			"created_at": ago.Short(comment.CreatedAt),
			"properties": comment.Properties.V,
			"user":       author.Public(),
		})
	}

	return grouped, nil
}

// isPublicFile catches top-level public/ files, like favicon.png, that the
// GET /{pen} route would otherwise shadow...
func isPublicFile(name string) bool {
	if name == "" || strings.Contains(name, "/") || strings.HasPrefix(name, ".") {
		return false
	}

	info, err := os.Stat(filepath.Join("public", name))

	return err == nil && info.Mode().IsRegular()
}

func newSlug(r *web.Request) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	for {
		b := make([]byte, 10)
		_, _ = rand.Read(b)
		for i := range b {
			b[i] = alphabet[int(b[i])%len(alphabet)]
		}

		taken, err := model.Query[models.Pen]().WhereEq("slug", string(b)).Exists(r)
		if err != nil || !taken {
			return string(b)
		}
	}
}
