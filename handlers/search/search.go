package search

import (
	"html"
	"regexp"
	"strings"

	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
)

const limit = 3

type Params struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	params, err := r.Query[Params]()
	if err != nil {
		return web.Fail(err)
	}
	terms := strings.TrimSpace(params.Search)
	user := models.CurrentUser(r)

	all := search.Query[models.Pen](terms).WhereEq("visibility", "public")
	if user != nil {
		all = all.WhereNe("user_id", user.ID)
	}
	allPens, err := all.Limit(limit).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := search.Query[models.User](terms).Limit(limit).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	results := map[string]any{
		"allPens": formatPens(allPens, terms),
		"users":   formatUsers(users, terms),
	}

	if user != nil {
		owned, err := search.Query[models.Pen](terms).WhereEq("user_id", user.ID).Limit(limit).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		results["ownedPens"] = formatPens(owned, terms)
	}

	return web.JSON(results)
}

func formatPens(pens []models.Pen, terms string) []map[string]string {
	formatted := []map[string]string{}
	for _, pen := range pens {
		formatted = append(formatted, map[string]string{
			"slug":        pen.Slug,
			"title":       highlight(pen.TitleText(), terms),
			"description": highlight(pen.DescriptionText(), terms),
		})
	}

	return formatted
}

func formatUsers(users []models.User, terms string) []map[string]string {
	formatted := []map[string]string{}
	for _, user := range users {
		formatted = append(formatted, map[string]string{
			"slug":     user.Username,
			"name":     highlight(user.Name, terms),
			"username": highlight(user.Username, terms),
		})
	}

	return formatted
}

// highlight escapes the value and wraps matches in <em>, the markup the search box renders...
func highlight(value, terms string) string {
	escaped := html.EscapeString(value)
	if terms == "" {
		return escaped
	}

	pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(html.EscapeString(terms)))

	return pattern.ReplaceAllString(escaped, "<em>$0</em>")
}
