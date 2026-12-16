package settings

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/color"
	stddraw "image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"strconv"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// maxPhotoSide is the longest side a stored profile photo keeps. Jetstream
// stores the upload as-is on disk; here photos live in Postgres, so they're
// resized and re-encoded as JPEG to stay small...
const maxPhotoSide = 512

// maxPhotoBytes caps the stored JPEG, shrinking it further if needed.
const maxPhotoBytes = 300 * 1024

func normalizePhoto(upload *web.Upload) ([]byte, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	src, _, err := image.Decode(file)
	if err != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "The photo must be an image.")
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w > maxPhotoSide || h > maxPhotoSide {
		if w >= h {
			h = max(1, h*maxPhotoSide/w)
			w = maxPhotoSide
		} else {
			w = max(1, w*maxPhotoSide/h)
			h = maxPhotoSide
		}
	}

	// Flatten onto white so transparent PNG/GIF/WebP areas don't turn black in JPEG...
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	stddraw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, stddraw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, stddraw.Over, nil)

	for _, quality := range []int{85, 75, 65, 50} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
		if buf.Len() <= maxPhotoBytes {
			return buf.Bytes(), nil
		}
	}

	return nil, web.Errorf(http.StatusUnprocessableEntity, "The photo is too large.")
}

// storePhoto replaces the user's stored photo and records a new version in
// users.profile_photo_path, which both shows the Remove Photo button and
// changes the photo URL so browsers don't keep a cached older photo...
func storePhoto(r *web.Request, user *models.User, upload *web.Upload) error {
	contents, err := normalizePhoto(upload)
	if err != nil {
		return err
	}

	version := make([]byte, 8)
	_, _ = rand.Read(version)
	path := hex.EncodeToString(version)
	now := date.Now(r)

	return db.Transaction(r, func(ctx context.Context) error {
		photos := db.Table("profile_photos").WhereEq("user_id", user.ID)
		exists, err := photos.Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			_, err = photos.Update(ctx, db.Values{"content_type": "image/jpeg", "contents": contents, "updated_at": now})
		} else {
			err = db.Table("profile_photos").Insert(ctx, db.Values{
				"user_id": user.ID, "content_type": "image/jpeg", "contents": contents, "created_at": now, "updated_at": now,
			})
		}
		if err != nil {
			return err
		}

		return model.Update(ctx, user, db.Values{"profile_photo_path": path})
	})
}

func deletePhoto(ctx context.Context, user *models.User) error {
	if _, err := db.Table("profile_photos").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
		return err
	}

	return model.Update(ctx, user, db.Values{"profile_photo_path": nil})
}

// DeletePhoto removes the current user's profile photo, like Jetstream's
// ProfilePhotoController...
func DeletePhoto(r *web.Request) *web.Response {
	if err := deletePhoto(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// ShowPhoto serves a stored profile photo.
func ShowPhoto(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	photo, err := db.Table("profile_photos").WhereEq("user_id", id).First[models.ProfilePhoto](r)
	if err != nil {
		return web.Fail(err)
	}

	response := web.Text(string(photo.Contents)).
		WithHeader("Content-Type", photo.ContentType).
		WithHeader("X-Content-Type-Options", "nosniff")
	if r.URL.Query().Has("v") {
		response = response.WithHeader("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		response = response.WithHeader("Cache-Control", "public, max-age=3600")
	}

	return response
}
