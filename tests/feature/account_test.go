package feature_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/webtest"
)

func savePen(t *testing.T, client interface {
	Post(string, url.Values) *webtest.Response
}, slug string) {
	t.Helper()
	client.Post("/", url.Values{
		"slug": {slug}, "title": {"T"}, "content": {"print(1)"}, "visibility": {"public"},
	}).AssertRedirect("/" + slug)
}

func TestChangingAPensSlug(t *testing.T) {
	client, _ := register(t)
	savePen(t, client, "old-slug")
	savePen(t, client, "taken-slug")

	update := func(slug string) url.Values {
		return url.Values{"slug": {slug}, "title": {"T2"}, "content": {"print(2)"}, "visibility": {"public"}}
	}

	client.Put("/old-slug", update("taken-slug")).AssertInvalid("slug")
	client.Get("/old-slug").AssertOK().AssertProp("pen.slug", "old-slug")

	client.Put("/old-slug", update("new-slug")).AssertRedirect("/new-slug")
	client.Get("/new-slug").AssertOK().AssertProp("pen.slug", "new-slug").AssertProp("pen.title", "T2")
	client.Get("/old-slug").AssertNotFound()

	// Saving without changing the slug still works.
	client.Put("/new-slug", update("new-slug")).AssertRedirect("/new-slug")
}

func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func profile(name string) url.Values {
	return url.Values{"_method": {"PUT"}, "name": {name}, "username": {"ada"}, "email": {"ada@example.com"}}
}

func TestProfilePhotoUploadShowAndRemove(t *testing.T) {
	client, _ := register(t)
	client.Get("/settings/profile").AssertOK().AssertProp("jetstream.managesProfilePhotos", true).
		AssertProp("user.profile_photo_path", nil)

	client.Upload("/user/profile-information", profile("Ada Lovelace"),
		webtest.File{Field: "photo", Name: "me.png", Content: picture(t, 1200, 800)}).
		AssertRedirect("/settings/profile")

	page := client.Get("/settings/profile").AssertOK()
	photoURL := page.Prop[string]("user.profile_photo_url")
	if !strings.HasPrefix(photoURL, "/profile-photos/1?v=") {
		t.Fatalf("profile_photo_url = %q, want /profile-photos/1?v=...", photoURL)
	}
	if page.Prop[*string]("user.profile_photo_path") == nil {
		t.Fatal("profile_photo_path is nil after upload, so Remove Photo stays hidden")
	}

	photo := client.Get("/profile-photos/1?v=abc").AssertOK().AssertHeader("Content-Type", "image/jpeg").
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	cfg, err := jpeg.DecodeConfig(bytes.NewReader([]byte(photo.Body)))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 512 || cfg.Height != 341 {
		t.Fatalf("stored photo is %dx%d, want 512x341", cfg.Width, cfg.Height)
	}

	client.From("/settings/profile").Delete("/user/profile-photo").AssertRedirect("/settings/profile")
	client.Get("/settings/profile").AssertOK().AssertProp("user.profile_photo_path", nil)
	client.Get("/profile-photos/1").AssertNotFound()
	client.AssertDatabaseCount("profile_photos", 0)
}

func TestProfilePhotoRejectsNonImages(t *testing.T) {
	client, _ := register(t)
	client.Upload("/user/profile-information", profile("Ada Lovelace"),
		webtest.File{Field: "photo", Name: "me.txt", Content: []byte("not an image")}).
		AssertInvalidIn("updateProfileInformation", "photo")
}

func TestDeletingAnAccount(t *testing.T) {
	client, username := register(t)
	savePen(t, client, "ada-pen")
	client.From("/settings/profile").Upload("/user/profile-information", profile("Ada Lovelace"),
		webtest.File{Field: "photo", Name: "me.png", Content: picture(t, 100, 100)}).AssertRedirect("/settings/profile")

	client.Post("/user", url.Values{"_method": {"DELETE"}, "password": {"wrong-password"}}).AssertInvalid("password")
	client.AssertDatabaseHas("users", map[string]any{"username": username})

	client.Post("/user", url.Values{"_method": {"DELETE"}, "password": {"password123"}}).AssertRedirect("/")
	client.Get("/settings/profile").AssertRedirect("/login")
	client.AssertDatabaseMissing("users", map[string]any{"username": username})
	client.AssertDatabaseCount("pens", 0)
	client.AssertDatabaseCount("profile_photos", 0)
	client.Get("/ada-pen").AssertNotFound()
}
