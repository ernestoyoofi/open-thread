package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const (
	defaultPageSize  = 20
	maxPageSize      = 50
	maxPostChars     = 500
	maxMediaPerPost  = 4
	postSelectFields = `p.id, u.id, u.handle, u.display_name, p.body, p.created_at, p.edited_at, 0`
)

var (
	errMediaUnavailable = errors.New("media unavailable")
	errThreadNotFound   = errors.New("thread not found")
	errReplyNotFound    = errors.New("reply not found")
	errNotOwner         = errors.New("not owner")
)

type postInput struct {
	Body     string  `json:"body"`
	MediaIDs []int64 `json:"media_ids"`
}

type validatedPost struct {
	Body     string
	MediaIDs []int64
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (a *App) handleListThreads(w http.ResponseWriter, r *http.Request) {
	viewer := viewerFrom(r.Context())
	author := r.URL.Query().Get("author")
	if author != "" && author != "me" {
		writeValidationError(w, map[string]string{"author": "Use author=me or leave it empty."})
		return
	}

	var authorID int64
	if author == "me" {
		if viewer == nil {
			writeAuthError(w, errNoToken)
			return
		}
		authorID = viewer.ID
	}

	var cursorID int64
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			writeValidationError(w, map[string]string{"cursor": "Cursor must be a positive thread id."})
			return
		}
		cursorID = parsed
	}

	limit := defaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxPageSize {
			writeValidationError(w, map[string]string{"limit": "Limit must be between 1 and 50."})
			return
		}
		limit = parsed
	}

	rows, err := a.db.Query(r.Context(), `
		SELECT p.id, u.id, u.handle, u.display_name, p.body, p.created_at, p.edited_at,
			(SELECT count(*)::int FROM posts reply WHERE reply.parent_id = p.id)
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.parent_id IS NULL
			AND ($1::bigint = 0 OR p.author_id = $1)
			AND ($2::bigint = 0 OR p.id < $2)
		ORDER BY p.id DESC
		LIMIT $3`,
		authorID, cursorID, limit+1,
	)
	if err != nil {
		writeInternalError(w, a, "list threads", err)
		return
	}
	defer rows.Close()

	threads := make([]Post, 0, limit+1)
	for rows.Next() {
		post, err := scanPost(rows, viewerID(viewer))
		if err != nil {
			writeInternalError(w, a, "scan thread", err)
			return
		}
		threads = append(threads, post)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, a, "iterate threads", err)
		return
	}

	var nextCursor *string
	if len(threads) > limit {
		threads = threads[:limit]
		cursor := strconv.FormatInt(threads[limit-1].ID, 10)
		nextCursor = &cursor
	}

	ptrs := make([]*Post, len(threads))
	for i := range threads {
		ptrs[i] = &threads[i]
	}
	if err := a.attachMedia(r.Context(), ptrs); err != nil {
		writeInternalError(w, a, "load thread media", err)
		return
	}
	writeJSON(w, http.StatusOK, threadsResponse{Threads: threads, NextCursor: nextCursor})
}

func (a *App) handleGetThread(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "thread_not_found", "That thread does not exist.")
		return
	}
	viewer := viewerFrom(r.Context())

	thread, err := scanPost(a.db.QueryRow(r.Context(), `
		SELECT `+postSelectFields+`
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id = $1 AND p.parent_id IS NULL`, id), viewerID(viewer))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "thread_not_found", "That thread does not exist.")
		return
	}
	if err != nil {
		writeInternalError(w, a, "get thread", err)
		return
	}

	rows, err := a.db.Query(r.Context(), `
		SELECT `+postSelectFields+`
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.parent_id = $1
		ORDER BY p.id ASC`, id)
	if err != nil {
		writeInternalError(w, a, "list replies", err)
		return
	}
	defer rows.Close()

	replies := make([]Post, 0)
	for rows.Next() {
		reply, err := scanPost(rows, viewerID(viewer))
		if err != nil {
			writeInternalError(w, a, "scan reply", err)
			return
		}
		replies = append(replies, reply)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, a, "iterate replies", err)
		return
	}

	thread.ReplyCount = len(replies)
	postPtrs := make([]*Post, 0, len(replies)+1)
	postPtrs = append(postPtrs, &thread)
	for i := range replies {
		postPtrs = append(postPtrs, &replies[i])
	}
	if err := a.attachMedia(r.Context(), postPtrs); err != nil {
		writeInternalError(w, a, "load thread detail media", err)
		return
	}
	writeJSON(w, http.StatusOK, threadResponse{Thread: thread, Replies: replies})
}

func (a *App) handleCreateThread(w http.ResponseWriter, r *http.Request) {
	input, ok := a.readPostInput(w, r)
	if !ok {
		return
	}
	viewer := viewerFrom(r.Context())
	ctx := r.Context()

	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeInternalError(w, a, "begin thread transaction", err)
		return
	}
	defer tx.Rollback(ctx)

	if err := checkMediaForPost(ctx, tx, viewer.ID, nil, input.MediaIDs); err != nil {
		a.writePostError(w, err, "thread")
		return
	}

	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO posts (author_id, body) VALUES ($1, $2) RETURNING id`,
		viewer.ID, input.Body,
	).Scan(&id); err != nil {
		writeInternalError(w, a, "insert thread", err)
		return
	}
	if err := insertPostMedia(ctx, tx, id, input.MediaIDs); err != nil {
		writeInternalError(w, a, "attach thread media", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeInternalError(w, a, "commit thread", err)
		return
	}

	thread, err := a.loadPost(ctx, id, viewer.ID)
	if err != nil {
		writeInternalError(w, a, "load created thread", err)
		return
	}
	writeJSON(w, http.StatusCreated, threadPostResponse{Thread: thread})
}

func (a *App) handleCreateReply(w http.ResponseWriter, r *http.Request) {
	threadID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "thread_not_found", "That thread does not exist.")
		return
	}
	input, ok := a.readPostInput(w, r)
	if !ok {
		return
	}
	viewer := viewerFrom(r.Context())
	ctx := r.Context()

	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeInternalError(w, a, "begin reply transaction", err)
		return
	}
	defer tx.Rollback(ctx)

	var parentID int64
	err = tx.QueryRow(ctx, `SELECT id FROM posts WHERE id = $1 AND parent_id IS NULL FOR SHARE`, threadID).Scan(&parentID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "thread_not_found", "That thread does not exist.")
		return
	}
	if err != nil {
		writeInternalError(w, a, "lock thread for reply", err)
		return
	}

	if err := checkMediaForPost(ctx, tx, viewer.ID, nil, input.MediaIDs); err != nil {
		a.writePostError(w, err, "reply")
		return
	}

	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO posts (author_id, parent_id, body) VALUES ($1, $2, $3) RETURNING id`,
		viewer.ID, parentID, input.Body,
	).Scan(&id); err != nil {
		writeInternalError(w, a, "insert reply", err)
		return
	}
	if err := insertPostMedia(ctx, tx, id, input.MediaIDs); err != nil {
		writeInternalError(w, a, "attach reply media", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeInternalError(w, a, "commit reply", err)
		return
	}

	reply, err := a.loadPost(ctx, id, viewer.ID)
	if err != nil {
		writeInternalError(w, a, "load created reply", err)
		return
	}
	writeJSON(w, http.StatusCreated, replyResponse{Reply: reply})
}

func (a *App) handleUpdateThread(w http.ResponseWriter, r *http.Request) {
	a.updatePost(w, r, true)
}

func (a *App) handleUpdateReply(w http.ResponseWriter, r *http.Request) {
	a.updatePost(w, r, false)
}

func (a *App) updatePost(w http.ResponseWriter, r *http.Request, threadOnly bool) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "That post does not exist.")
		return
	}
	input, ok := a.readPostInput(w, r)
	if !ok {
		return
	}
	viewer := viewerFrom(r.Context())
	ctx := r.Context()

	kindClause := "parent_id IS NOT NULL"
	notFoundCode, notFoundMessage := "reply_not_found", "That reply does not exist."
	noun := "reply"
	if threadOnly {
		kindClause = "parent_id IS NULL"
		notFoundCode, notFoundMessage = "thread_not_found", "That thread does not exist."
		noun = "thread"
	}

	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeInternalError(w, a, "begin update transaction", err)
		return
	}
	defer tx.Rollback(ctx)

	var authorID int64
	err = tx.QueryRow(ctx, `SELECT author_id FROM posts WHERE id = $1 AND `+kindClause+` FOR UPDATE`, id).Scan(&authorID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, notFoundCode, notFoundMessage)
		return
	}
	if err != nil {
		writeInternalError(w, a, "lock post for update", err)
		return
	}
	if authorID != viewer.ID {
		writeError(w, http.StatusForbidden, "forbidden", "You can only edit your own "+noun+".")
		return
	}

	if err := checkMediaForPost(ctx, tx, viewer.ID, &id, input.MediaIDs); err != nil {
		a.writePostError(w, err, noun)
		return
	}

	kept := make(map[int64]bool, len(input.MediaIDs))
	for _, mediaID := range input.MediaIDs {
		kept[mediaID] = true
	}

	rows, err := tx.Query(ctx, `
		SELECT m.id, m.object_key
		FROM media m
		JOIN post_media pm ON pm.media_id = m.id
		WHERE pm.post_id = $1`, id)
	if err != nil {
		writeInternalError(w, a, "load attached media", err)
		return
	}
	var removedIDs []int64
	var removedKeys []string
	for rows.Next() {
		var mediaID int64
		var key string
		if err := rows.Scan(&mediaID, &key); err != nil {
			rows.Close()
			writeInternalError(w, a, "scan attached media", err)
			return
		}
		if !kept[mediaID] {
			removedIDs = append(removedIDs, mediaID)
			removedKeys = append(removedKeys, key)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		writeInternalError(w, a, "iterate attached media", err)
		return
	}

	if _, err := tx.Exec(ctx, `UPDATE posts SET body = $1, edited_at = now() WHERE id = $2`, input.Body, id); err != nil {
		writeInternalError(w, a, "update post body", err)
		return
	}
	if _, err := tx.Exec(ctx, `DELETE FROM post_media WHERE post_id = $1`, id); err != nil {
		writeInternalError(w, a, "reset post media", err)
		return
	}
	if err := insertPostMedia(ctx, tx, id, input.MediaIDs); err != nil {
		writeInternalError(w, a, "replace post media", err)
		return
	}
	if len(removedIDs) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = ANY($1)`, removedIDs); err != nil {
			writeInternalError(w, a, "delete removed media", err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		writeInternalError(w, a, "commit post update", err)
		return
	}

	a.deleteObjects(ctx, removedKeys)

	post, err := a.loadPost(ctx, id, viewer.ID)
	if err != nil {
		writeInternalError(w, a, "load updated post", err)
		return
	}
	if threadOnly {
		writeJSON(w, http.StatusOK, threadPostResponse{Thread: post})
		return
	}
	writeJSON(w, http.StatusOK, replyResponse{Reply: post})
}

func (a *App) handleDeleteThread(w http.ResponseWriter, r *http.Request) {
	a.deletePost(w, r, true)
}

func (a *App) handleDeleteReply(w http.ResponseWriter, r *http.Request) {
	a.deletePost(w, r, false)
}

func (a *App) deletePost(w http.ResponseWriter, r *http.Request, threadOnly bool) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "That post does not exist.")
		return
	}
	viewer := viewerFrom(r.Context())
	ctx := r.Context()

	kindClause := "parent_id IS NOT NULL"
	notFoundCode, notFoundMessage := "reply_not_found", "That reply does not exist."
	noun := "reply"
	if threadOnly {
		kindClause = "parent_id IS NULL"
		notFoundCode, notFoundMessage = "thread_not_found", "That thread does not exist."
		noun = "thread"
	}

	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeInternalError(w, a, "begin delete transaction", err)
		return
	}
	defer tx.Rollback(ctx)

	var authorID int64
	err = tx.QueryRow(ctx, `SELECT author_id FROM posts WHERE id = $1 AND `+kindClause+` FOR UPDATE`, id).Scan(&authorID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, notFoundCode, notFoundMessage)
		return
	}
	if err != nil {
		writeInternalError(w, a, "lock post for delete", err)
		return
	}
	if authorID != viewer.ID {
		writeError(w, http.StatusForbidden, "forbidden", "You can only delete your own "+noun+".")
		return
	}

	rows, err := tx.Query(ctx, `
		SELECT m.id, m.object_key
		FROM media m
		JOIN post_media pm ON pm.media_id = m.id
		JOIN posts p ON p.id = pm.post_id
		WHERE p.id = $1 OR p.parent_id = $1`, id)
	if err != nil {
		writeInternalError(w, a, "load media for delete", err)
		return
	}
	var mediaIDs []int64
	var objectKeys []string
	for rows.Next() {
		var mediaID int64
		var key string
		if err := rows.Scan(&mediaID, &key); err != nil {
			rows.Close()
			writeInternalError(w, a, "scan media for delete", err)
			return
		}
		mediaIDs = append(mediaIDs, mediaID)
		objectKeys = append(objectKeys, key)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		writeInternalError(w, a, "iterate media for delete", err)
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM posts WHERE id = $1`, id); err != nil {
		writeInternalError(w, a, "delete post", err)
		return
	}
	if len(mediaIDs) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM media WHERE id = ANY($1)`, mediaIDs); err != nil {
			writeInternalError(w, a, "delete post media", err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		writeInternalError(w, a, "commit post delete", err)
		return
	}

	a.deleteObjects(ctx, objectKeys)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) readPostInput(w http.ResponseWriter, r *http.Request) (validatedPost, bool) {
	var input postInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Send a valid JSON object with body and media_ids.")
		return validatedPost{}, false
	}
	validated, fields := validatePostInput(input)
	if len(fields) > 0 {
		writeValidationError(w, fields)
		return validatedPost{}, false
	}
	return validated, true
}

func validatePostInput(input postInput) (validatedPost, map[string]string) {
	fields := make(map[string]string)
	body := strings.TrimSpace(input.Body)
	if strings.ContainsRune(body, '\x00') {
		fields["body"] = "Text cannot contain null characters."
	} else if utf8.RuneCountInString(body) > maxPostChars {
		fields["body"] = "Keep it to 500 characters or fewer."
	}

	ids := make([]int64, 0, len(input.MediaIDs))
	switch {
	case len(input.MediaIDs) > maxMediaPerPost:
		fields["media_ids"] = "Add up to 4 photos."
	default:
		seen := make(map[int64]bool, len(input.MediaIDs))
		for _, id := range input.MediaIDs {
			if id <= 0 {
				fields["media_ids"] = "Photo ids must be positive numbers."
				break
			}
			if seen[id] {
				fields["media_ids"] = "Each photo can only be attached once."
				break
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}

	if body == "" && len(ids) == 0 {
		fields["body"] = "Write something or add at least one photo."
	}
	return validatedPost{Body: body, MediaIDs: ids}, fields
}

func checkMediaForPost(ctx context.Context, tx pgx.Tx, ownerID int64, postID *int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
		SELECT m.id, m.owner_id, pm.post_id
		FROM media m
		LEFT JOIN post_media pm ON pm.media_id = m.id
		WHERE m.id = ANY($1)
		FOR UPDATE OF m`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	type mediaState struct {
		ownerID    int64
		attachedTo *int64
	}
	found := make(map[int64]mediaState, len(ids))
	for rows.Next() {
		var id, ownerID int64
		var attachedTo *int64
		if err := rows.Scan(&id, &ownerID, &attachedTo); err != nil {
			return err
		}
		found[id] = mediaState{ownerID: ownerID, attachedTo: attachedTo}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, id := range ids {
		state, ok := found[id]
		if !ok || state.ownerID != ownerID {
			return errMediaUnavailable
		}
		if state.attachedTo != nil && (postID == nil || *state.attachedTo != *postID) {
			return errMediaUnavailable
		}
	}
	return nil
}

func insertPostMedia(ctx context.Context, tx pgx.Tx, postID int64, ids []int64) error {
	for position, mediaID := range ids {
		if _, err := tx.Exec(ctx, `
			INSERT INTO post_media (post_id, media_id, position) VALUES ($1, $2, $3)`,
			postID, mediaID, position,
		); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) writePostError(w http.ResponseWriter, err error, noun string) {
	if errors.Is(err, errMediaUnavailable) {
		writeValidationError(w, map[string]string{"media_ids": "One of the photos is no longer available. Upload it again."})
		return
	}
	writeInternalError(w, a, "validate "+noun+" media", err)
}

func (a *App) loadPost(ctx context.Context, id, viewerIDValue int64) (Post, error) {
	post, err := scanPost(a.db.QueryRow(ctx, `
		SELECT p.id, u.id, u.handle, u.display_name, p.body, p.created_at, p.edited_at,
			(SELECT count(*)::int FROM posts reply WHERE reply.parent_id = p.id)
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id = $1`, id), viewerIDValue)
	if err != nil {
		return Post{}, err
	}
	if err := a.attachMedia(ctx, []*Post{&post}); err != nil {
		return Post{}, err
	}
	return post, nil
}

func (a *App) attachMedia(ctx context.Context, posts []*Post) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]int64, len(posts))
	byID := make(map[int64]*Post, len(posts))
	for i, post := range posts {
		ids[i] = post.ID
		byID[post.ID] = post
		if post.Media == nil {
			post.Media = []Media{}
		}
	}

	rows, err := a.db.Query(ctx, `
		SELECT pm.post_id, m.id, m.object_key, m.content_type, m.width, m.height
		FROM post_media pm
		JOIN media m ON m.id = pm.media_id
		WHERE pm.post_id = ANY($1)
		ORDER BY pm.post_id, pm.position`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var postID int64
		var key string
		var media Media
		if err := rows.Scan(&postID, &media.ID, &key, &media.ContentType, &media.Width, &media.Height); err != nil {
			return err
		}
		media.URL = a.objects.PublicURL(key)
		if post, ok := byID[postID]; ok {
			post.Media = append(post.Media, media)
		}
	}
	return rows.Err()
}

func scanPost(scanner rowScanner, viewerIDValue int64) (Post, error) {
	var post Post
	var editedAt *time.Time
	err := scanner.Scan(
		&post.ID,
		&post.Author.ID,
		&post.Author.Handle,
		&post.Author.DisplayName,
		&post.Body,
		&post.CreatedAt,
		&editedAt,
		&post.ReplyCount,
	)
	if err != nil {
		return Post{}, err
	}
	post.EditedAt = editedAt
	post.Owned = viewerIDValue != 0 && post.Author.ID == viewerIDValue
	post.Media = []Media{}
	return post, nil
}

func (a *App) deleteObjects(ctx context.Context, keys []string) {
	for _, key := range keys {
		if err := a.objects.Delete(ctx, key); err != nil {
			a.logger.Error("delete object", "key", key, "error", err)
		}
	}
}

func viewerID(user *User) int64 {
	if user == nil {
		return 0
	}
	return user.ID
}
