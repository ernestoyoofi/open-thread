package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	_ "golang.org/x/image/webp"
)

const (
	maxMediaBytes      = 5 << 20
	maxUploadRequest   = maxMediaBytes + (1 << 20)
	maxImageDimension  = 12000
	mediaCleanupPeriod = 30 * time.Minute
	mediaMaxAge        = 24 * time.Hour
)

var (
	errUnsupportedImage = errors.New("unsupported image")
	errImageDimensions  = errors.New("image dimensions out of range")
	errMediaNotFound    = errors.New("media not found")
	errMediaNotOwned    = errors.New("media not owned")
	errMediaAttached    = errors.New("media attached")
)

type imageFormat struct {
	contentType string
	extension   string
}

var allowedImageFormats = map[string]imageFormat{
	"jpeg": {contentType: "image/jpeg", extension: "jpg"},
	"png":  {contentType: "image/png", extension: "png"},
	"gif":  {contentType: "image/gif", extension: "gif"},
	"webp": {contentType: "image/webp", extension: "webp"},
}

func (a *App) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadRequest)
	if err := r.ParseMultipartForm(maxUploadRequest); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "Each photo must be 5 MB or smaller.")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_upload", "Upload one image in the file field.")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_upload", "Upload one image in the file field.")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxMediaBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_upload", "The photo could not be read. Try again.")
		return
	}
	if len(data) > maxMediaBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "Each photo must be 5 MB or smaller.")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "empty_file", "That file is empty.")
		return
	}

	format, width, height, err := inspectImage(data)
	if errors.Is(err, errUnsupportedImage) {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Use a JPEG, PNG, GIF, or WebP image.")
		return
	}
	if errors.Is(err, errImageDimensions) {
		writeError(w, http.StatusBadRequest, "image_too_large", "Image dimensions must be between 1 and 12000 pixels.")
		return
	}
	if err != nil {
		writeInternalError(w, a, "inspect image", err)
		return
	}

	viewer := viewerFrom(r.Context())
	random, err := randomHex(16)
	if err != nil {
		writeInternalError(w, a, "generate media key", err)
		return
	}
	objectKey := fmt.Sprintf("media/%d/%s.%s", viewer.ID, random, format.extension)

	ctx := r.Context()
	if err := a.objects.Put(ctx, objectKey, format.contentType, data); err != nil {
		writeInternalError(w, a, "store media object", err)
		return
	}

	var media Media
	err = a.db.QueryRow(ctx, `
		INSERT INTO media (owner_id, object_key, content_type, byte_size, width, height)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		viewer.ID, objectKey, format.contentType, len(data), width, height,
	).Scan(&media.ID)
	if err != nil {
		a.deleteObjects(ctx, []string{objectKey})
		writeInternalError(w, a, "insert media row", err)
		return
	}
	media.URL = a.objects.PublicURL(objectKey)
	media.ContentType = format.contentType
	media.Width = width
	media.Height = height
	writeJSON(w, http.StatusCreated, mediaResponse{Media: media})
}

func (a *App) handleDeleteMedia(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "media_not_found", "That photo does not exist.")
		return
	}
	viewer := viewerFrom(r.Context())
	ctx := r.Context()

	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeInternalError(w, a, "begin media delete", err)
		return
	}
	defer tx.Rollback(ctx)

	var ownerID int64
	var objectKey string
	var attached bool
	err = tx.QueryRow(ctx, `
		SELECT m.owner_id, m.object_key,
			EXISTS (SELECT 1 FROM post_media pm WHERE pm.media_id = m.id)
		FROM media m
		WHERE m.id = $1
		FOR UPDATE OF m`, id,
	).Scan(&ownerID, &objectKey, &attached)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "media_not_found", "That photo does not exist.")
		return
	}
	if err != nil {
		writeInternalError(w, a, "lock media for delete", err)
		return
	}
	if ownerID != viewer.ID {
		writeError(w, http.StatusForbidden, "forbidden", "You can only remove photos you uploaded.")
		return
	}
	if attached {
		writeError(w, http.StatusConflict, "media_in_use", "This photo is already part of a post. Remove it there instead.")
		return
	}
	if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = $1`, id); err != nil {
		writeInternalError(w, a, "delete media row", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeInternalError(w, a, "commit media delete", err)
		return
	}

	a.deleteObjects(ctx, []string{objectKey})
	w.WriteHeader(http.StatusNoContent)
}

func inspectImage(data []byte) (imageFormat, int, int, error) {
	config, name, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return imageFormat{}, 0, 0, errUnsupportedImage
	}
	format, ok := allowedImageFormats[name]
	if !ok {
		return imageFormat{}, 0, 0, errUnsupportedImage
	}
	if config.Width < 1 || config.Height < 1 || config.Width > maxImageDimension || config.Height > maxImageDimension {
		return imageFormat{}, 0, 0, errImageDimensions
	}
	return format, config.Width, config.Height, nil
}

func (a *App) RunMediaCleanup(ctx context.Context) {
	ticker := time.NewTicker(mediaCleanupPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			removed, err := a.CleanupOrphanMedia(ctx)
			if err != nil {
				a.logger.Error("cleanup orphan media", "error", err)
				continue
			}
			if removed > 0 {
				a.logger.Info("cleanup orphan media", "removed", removed)
			}
		}
	}
}

func (a *App) CleanupOrphanMedia(ctx context.Context) (int, error) {
	rows, err := a.db.Query(ctx, `
		DELETE FROM media m
		WHERE m.created_at < now() - make_interval(secs => $1)
			AND NOT EXISTS (SELECT 1 FROM post_media pm WHERE pm.media_id = m.id)
		RETURNING m.object_key`, mediaMaxAge.Seconds())
	if err != nil {
		return 0, err
	}
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return 0, err
		}
		keys = append(keys, key)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, key := range keys {
		if err := a.objects.Delete(ctx, key); err != nil {
			a.logger.Error("delete orphan object", "key", key, "error", err)
		}
	}
	return len(keys), nil
}
