package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"open-thread/backend/internal/config"
	"open-thread/backend/internal/storage"
	"open-thread/backend/internal/store"
)

const (
	testDatabaseURL    = "postgres://openthread:openthread@127.0.0.1:5432/openthread_test?sslmode=disable"
	testS3Endpoint     = "http://127.0.0.1:9000"
	testS3PublicURL    = "http://localhost:9000"
	testS3AccessKey    = "OPENTHREADADMIN"
	testS3SecretKey    = "openthread-rustfs-secret-2026"
	testS3Bucket       = "open-thread-media-test"
	testPublicURLStart = testS3PublicURL + "/" + testS3Bucket + "/"
)

type testEnv struct {
	app    *App
	server *httptest.Server
	db     *pgxpool.Pool
	client *http.Client
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	cfg := config.Config{
		Addr:               ":0",
		DatabaseURL:        envOr("TEST_DATABASE_URL", testDatabaseURL),
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		S3: config.S3{
			Endpoint:        envOr("TEST_S3_ENDPOINT", testS3Endpoint),
			PublicEndpoint:  envOr("TEST_S3_PUBLIC_ENDPOINT", testS3PublicURL),
			Region:          "us-east-1",
			Bucket:          envOr("TEST_S3_BUCKET", testS3Bucket),
			AccessKey:       envOr("TEST_S3_ACCESS_KEY", testS3AccessKey),
			SecretKey:       envOr("TEST_S3_SECRET_KEY", testS3SecretKey),
			PathStyle:       true,
			PublicPathStyle: true,
		},
	}

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	if _, err := db.Pool().Exec(ctx, `TRUNCATE users, posts, media, post_media RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate test database: %v", err)
	}

	objects, err := storage.New(ctx, cfg.S3)
	if err != nil {
		t.Fatalf("create storage client: %v", err)
	}
	if err := objects.EnsureBucket(ctx); err != nil {
		t.Fatalf("prepare test bucket: %v", err)
	}

	app := New(cfg, db.Pool(), objects, nil)
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)

	return &testEnv{
		app:    app,
		server: server,
		db:     db.Pool(),
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func (e *testEnv) request(t *testing.T, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode request body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, e.server.URL+path, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(t, req)
}

func (e *testEnv) send(t *testing.T, req *http.Request) (*http.Response, []byte) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp, data
}

func (e *testEnv) upload(t *testing.T, token, filename string, data []byte) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create multipart field: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write multipart field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart body: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, e.server.URL+"/api/v1/media", &buf)
	if err != nil {
		t.Fatalf("build upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(t, req)
}

func (e *testEnv) newUser(t *testing.T) sessionResponse {
	t.Helper()
	resp, body := e.request(t, http.MethodPost, "/api/v1/session", "", nil)
	requireStatus(t, resp, body, http.StatusCreated)
	session := decodeJSONBody[sessionResponse](t, body)
	if session.Token == "" || session.User.ID == 0 || session.User.Handle == "" || session.User.DisplayName == "" {
		t.Fatalf("incomplete session response: %s", body)
	}
	return session
}

func (e *testEnv) uploadImage(t *testing.T, token string, width, height int) mediaResponse {
	t.Helper()
	resp, body := e.upload(t, token, "photo.png", makePNG(t, width, height))
	requireStatus(t, resp, body, http.StatusCreated)
	return decodeJSONBody[mediaResponse](t, body)
}

func decodeJSONBody[T any](t *testing.T, body []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("decode response %s: %v", body, err)
	}
	return value
}

func requireStatus(t *testing.T, resp *http.Response, body []byte, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("%s %s: status %d, want %d; body: %s", resp.Request.Method, resp.Request.URL.Path, resp.StatusCode, want, body)
	}
}

func requireError(t *testing.T, body []byte, code string) errorEnvelope {
	t.Helper()
	envelope := decodeJSONBody[errorEnvelope](t, body)
	if envelope.Error.Code != code {
		t.Fatalf("error code = %q, want %q; body: %s", envelope.Error.Code, code, body)
	}
	if envelope.Error.Message == "" {
		t.Fatalf("error response has no message: %s", body)
	}
	return envelope
}

func makePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			img.Set(x, y, color.RGBA{R: uint8(200 + x), G: 80, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func fetchPublic(t *testing.T, url string) (*http.Response, []byte) {
	t.Helper()
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return resp, data
}

func createThread(t *testing.T, e *testEnv, token, body string, mediaIDs ...int64) Post {
	t.Helper()
	if mediaIDs == nil {
		mediaIDs = []int64{}
	}
	resp, raw := e.request(t, http.MethodPost, "/api/v1/threads", token, map[string]any{"body": body, "media_ids": mediaIDs})
	requireStatus(t, resp, raw, http.StatusCreated)
	return decodeJSONBody[threadPostResponse](t, raw).Thread
}

func createReply(t *testing.T, e *testEnv, token string, threadID int64, body string, mediaIDs ...int64) Post {
	t.Helper()
	if mediaIDs == nil {
		mediaIDs = []int64{}
	}
	resp, raw := e.request(t, http.MethodPost, "/api/v1/threads/"+itoa(threadID)+"/replies", token, map[string]any{"body": body, "media_ids": mediaIDs})
	requireStatus(t, resp, raw, http.StatusCreated)
	return decodeJSONBody[replyResponse](t, raw).Reply
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

func TestHealthAndSession(t *testing.T) {
	e := newTestEnv(t)

	resp, body := e.request(t, http.MethodGet, "/api/v1/healthz", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	health := decodeJSONBody[map[string]string](t, body)
	if health["status"] != "ok" || health["database"] != "ok" || health["storage"] != "ok" {
		t.Fatalf("unexpected health response: %s", body)
	}

	first := e.newUser(t)
	second := e.newUser(t)
	if first.Token == second.Token || first.User.ID == second.User.ID || first.User.Handle == second.User.Handle {
		t.Fatalf("sessions must be unique: %+v %+v", first, second)
	}

	var storedHash []byte
	if err := e.db.QueryRow(context.Background(), `SELECT token_hash FROM users WHERE id = $1`, first.User.ID).Scan(&storedHash); err != nil {
		t.Fatalf("read token hash: %v", err)
	}
	if bytes.Contains(storedHash, []byte(first.Token)) || string(storedHash) == first.Token {
		t.Fatal("session token must be stored as a hash, not in plaintext")
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/me", first.Token, nil)
	requireStatus(t, resp, body, http.StatusOK)
	me := decodeJSONBody[meResponse](t, body)
	if me.User != first.User {
		t.Fatalf("me = %+v, want %+v", me.User, first.User)
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/me", "", nil)
	requireStatus(t, resp, body, http.StatusUnauthorized)
	requireError(t, body, "unauthorized")

	resp, body = e.request(t, http.MethodGet, "/api/v1/me", "not-a-real-token", nil)
	requireStatus(t, resp, body, http.StatusUnauthorized)
	requireError(t, body, "unauthorized")

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", "", map[string]any{"body": "hello", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusUnauthorized)

	resp, body = e.request(t, http.MethodGet, "/api/v1/does-not-exist", "", nil)
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "not_found")
}

func TestCORS(t *testing.T) {
	e := newTestEnv(t)

	req, err := http.NewRequest(http.MethodOptions, e.server.URL+"/api/v1/threads", nil)
	if err != nil {
		t.Fatalf("build preflight: %v", err)
	}
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, _ := e.send(t, req)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("allow origin = %q", got)
	}
	if !strings.Contains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatalf("allow headers = %q", resp.Header.Get("Access-Control-Allow-Headers"))
	}

	req, err = http.NewRequest(http.MethodGet, e.server.URL+"/api/v1/threads", nil)
	if err != nil {
		t.Fatalf("build cross-origin request: %v", err)
	}
	req.Header.Set("Origin", "https://evil.example")
	resp, _ = e.send(t, req)
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("disallowed origin received allow origin header %q", got)
	}
}

func TestThreadLifecycleAndReplies(t *testing.T) {
	e := newTestEnv(t)
	alice := e.newUser(t)
	bob := e.newUser(t)

	thread := createThread(t, e, alice.Token, "  First thread\nwith two lines  ")
	if thread.Body != "First thread\nwith two lines" || thread.Author != alice.User || !thread.Owned || thread.ReplyCount != 0 || thread.EditedAt != nil {
		t.Fatalf("unexpected created thread: %+v", thread)
	}
	if thread.Media == nil || len(thread.Media) != 0 {
		t.Fatalf("new thread media should be an empty array: %+v", thread.Media)
	}

	threadPath := "/api/v1/threads/" + itoa(thread.ID)
	resp, body := e.request(t, http.MethodGet, "/api/v1/threads", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	feed := decodeJSONBody[threadsResponse](t, body)
	if len(feed.Threads) != 1 || feed.Threads[0].ID != thread.ID || feed.Threads[0].Owned {
		t.Fatalf("unexpected anonymous feed: %+v", feed)
	}
	if feed.NextCursor != nil {
		t.Fatalf("single page feed should have no cursor: %+v", feed.NextCursor)
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads", alice.Token, nil)
	requireStatus(t, resp, body, http.StatusOK)
	feed = decodeJSONBody[threadsResponse](t, body)
	if len(feed.Threads) != 1 || !feed.Threads[0].Owned {
		t.Fatalf("owner should see owned=true in feed: %+v", feed)
	}

	resp, body = e.request(t, http.MethodGet, threadPath, "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	detail := decodeJSONBody[threadResponse](t, body)
	if detail.Thread.ID != thread.ID || len(detail.Replies) != 0 || detail.Replies == nil {
		t.Fatalf("unexpected empty thread detail: %+v", detail)
	}

	resp, body = e.request(t, http.MethodPatch, threadPath, bob.Token, map[string]any{"body": "hijack", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusForbidden)
	requireError(t, body, "forbidden")

	resp, body = e.request(t, http.MethodDelete, threadPath, bob.Token, nil)
	requireStatus(t, resp, body, http.StatusForbidden)

	resp, body = e.request(t, http.MethodPatch, threadPath, alice.Token, map[string]any{"body": "Edited body", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusOK)
	edited := decodeJSONBody[threadPostResponse](t, body).Thread
	if edited.Body != "Edited body" || edited.EditedAt == nil || edited.Author != alice.User {
		t.Fatalf("unexpected edited thread: %+v", edited)
	}

	resp, body = e.request(t, http.MethodPatch, "/api/v1/threads/999999", alice.Token, map[string]any{"body": "x", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "thread_not_found")

	bobReply := createReply(t, e, bob.Token, thread.ID, "  Bob replies first  ")
	if bobReply.Body != "Bob replies first" || bobReply.Author != bob.User || !bobReply.Owned || bobReply.ReplyCount != 0 {
		t.Fatalf("unexpected bob reply: %+v", bobReply)
	}
	aliceReply := createReply(t, e, alice.Token, thread.ID, "Alice replies second")
	if aliceReply.Author != alice.User || !aliceReply.Owned {
		t.Fatalf("unexpected alice reply: %+v", aliceReply)
	}

	resp, body = e.request(t, http.MethodGet, threadPath, bob.Token, nil)
	requireStatus(t, resp, body, http.StatusOK)
	detail = decodeJSONBody[threadResponse](t, body)
	if len(detail.Replies) != 2 || detail.Thread.ReplyCount != 2 || detail.Thread.Owned || !detail.Replies[0].Owned || detail.Replies[1].Owned {
		t.Fatalf("unexpected thread detail with replies: %+v", detail)
	}
	if detail.Replies[0].ID != bobReply.ID || detail.Replies[1].ID != aliceReply.ID {
		t.Fatalf("replies should be ordered oldest first: %+v", detail.Replies)
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	feed = decodeJSONBody[threadsResponse](t, body)
	if len(feed.Threads) != 1 || feed.Threads[0].ReplyCount != 2 {
		t.Fatalf("feed should count replies: %+v", feed)
	}

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads/"+itoa(bobReply.ID)+"/replies", alice.Token, map[string]any{"body": "nested", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "thread_not_found")

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads/999999/replies", alice.Token, map[string]any{"body": "missing", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusNotFound)

	replyPath := "/api/v1/replies/" + itoa(bobReply.ID)
	resp, body = e.request(t, http.MethodPatch, "/api/v1/threads/"+itoa(bobReply.ID), bob.Token, map[string]any{"body": "wrong endpoint", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusNotFound)
	resp, body = e.request(t, http.MethodPatch, "/api/v1/replies/"+itoa(thread.ID), alice.Token, map[string]any{"body": "wrong endpoint", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusNotFound)

	resp, body = e.request(t, http.MethodPatch, replyPath, alice.Token, map[string]any{"body": "hijack", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusForbidden)
	resp, body = e.request(t, http.MethodPatch, replyPath, bob.Token, map[string]any{"body": "Bob edited", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusOK)
	updatedReply := decodeJSONBody[replyResponse](t, body).Reply
	if updatedReply.Body != "Bob edited" || updatedReply.EditedAt == nil {
		t.Fatalf("unexpected updated reply: %+v", updatedReply)
	}

	resp, body = e.request(t, http.MethodDelete, replyPath, alice.Token, nil)
	requireStatus(t, resp, body, http.StatusForbidden)
	resp, body = e.request(t, http.MethodDelete, "/api/v1/replies/"+itoa(thread.ID), bob.Token, nil)
	requireStatus(t, resp, body, http.StatusNotFound)
	resp, body = e.request(t, http.MethodDelete, replyPath, bob.Token, nil)
	requireStatus(t, resp, body, http.StatusNoContent)
	if len(body) != 0 {
		t.Fatalf("delete response should be empty, got %q", body)
	}

	resp, body = e.request(t, http.MethodGet, threadPath, "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	detail = decodeJSONBody[threadResponse](t, body)
	if len(detail.Replies) != 1 || detail.Thread.ReplyCount != 1 || detail.Replies[0].ID != aliceReply.ID {
		t.Fatalf("reply was not removed: %+v", detail)
	}

	resp, body = e.request(t, http.MethodDelete, threadPath, alice.Token, nil)
	requireStatus(t, resp, body, http.StatusNoContent)

	resp, body = e.request(t, http.MethodGet, threadPath, "", nil)
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "thread_not_found")

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	feed = decodeJSONBody[threadsResponse](t, body)
	if len(feed.Threads) != 0 {
		t.Fatalf("feed should be empty after delete: %+v", feed.Threads)
	}
}

func TestMediaUploadEditAndCleanup(t *testing.T) {
	e := newTestEnv(t)
	alice := e.newUser(t)
	bob := e.newUser(t)

	resp, body := e.upload(t, "", "photo.png", makePNG(t, 2, 3))
	requireStatus(t, resp, body, http.StatusUnauthorized)

	resp, body = e.upload(t, alice.Token, "note.txt", []byte("this is not an image"))
	requireStatus(t, resp, body, http.StatusUnsupportedMediaType)
	requireError(t, body, "unsupported_media_type")

	resp, body = e.upload(t, alice.Token, "empty.png", nil)
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "empty_file")

	tooLarge := bytes.Repeat([]byte{0x89}, maxMediaBytes+1)
	resp, body = e.upload(t, alice.Token, "huge.png", tooLarge)
	requireStatus(t, resp, body, http.StatusRequestEntityTooLarge)
	requireError(t, body, "file_too_large")

	first := e.uploadImage(t, alice.Token, 2, 3)
	if first.Media.ContentType != "image/png" || first.Media.Width != 2 || first.Media.Height != 3 {
		t.Fatalf("unexpected media metadata: %+v", first.Media)
	}
	if !strings.HasPrefix(first.Media.URL, testPublicURLStart) {
		t.Fatalf("public URL %q should start with %q", first.Media.URL, testPublicURLStart)
	}
	if strings.Contains(first.Media.URL, "127.0.0.1:9000") {
		t.Fatalf("public URL leaked the internal endpoint: %s", first.Media.URL)
	}
	if !strings.Contains(first.Media.URL, "/media/"+itoa(alice.User.ID)+"/") {
		t.Fatalf("public URL should contain the owner media path: %s", first.Media.URL)
	}
	publicResp, publicBytes := fetchPublic(t, first.Media.URL)
	if publicResp.StatusCode != http.StatusOK || publicResp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("public fetch status=%d content-type=%q", publicResp.StatusCode, publicResp.Header.Get("Content-Type"))
	}
	if !bytes.Equal(publicBytes, makePNG(t, 2, 3)) {
		t.Fatal("public object bytes differ from the uploaded image")
	}

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", bob.Token, map[string]any{"body": "steal", "media_ids": []int64{first.Media.ID}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	envelope := requireError(t, body, "validation_error")
	if envelope.Error.Fields["media_ids"] == "" {
		t.Fatalf("expected media_ids field error: %+v", envelope)
	}

	thread := createThread(t, e, alice.Token, "", first.Media.ID)
	if thread.Body != "" || len(thread.Media) != 1 || thread.Media[0] != first.Media {
		t.Fatalf("photo-only thread should carry the uploaded media: %+v", thread)
	}

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", alice.Token, map[string]any{"body": "reuse", "media_ids": []int64{first.Media.ID}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "validation_error")

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", bob.Token, map[string]any{"body": "reuse", "media_ids": []int64{first.Media.ID}})
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodDelete, "/api/v1/media/"+itoa(first.Media.ID), alice.Token, nil)
	requireStatus(t, resp, body, http.StatusConflict)
	requireError(t, body, "media_in_use")

	second := e.uploadImage(t, alice.Token, 4, 5)
	threadPath := "/api/v1/threads/" + itoa(thread.ID)
	resp, body = e.request(t, http.MethodPatch, threadPath, alice.Token, map[string]any{"body": "", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodPatch, threadPath, alice.Token, map[string]any{"body": "Now with a new photo", "media_ids": []int64{second.Media.ID}})
	requireStatus(t, resp, body, http.StatusOK)
	updated := decodeJSONBody[threadPostResponse](t, body).Thread
	if len(updated.Media) != 1 || updated.Media[0] != second.Media {
		t.Fatalf("thread media was not replaced: %+v", updated.Media)
	}
	oldResp, _ := fetchPublic(t, first.Media.URL)
	if oldResp.StatusCode == http.StatusOK {
		t.Fatalf("removed object is still public at %s", first.Media.URL)
	}

	third := e.uploadImage(t, alice.Token, 3, 3)
	resp, body = e.request(t, http.MethodDelete, "/api/v1/media/"+itoa(third.Media.ID), bob.Token, nil)
	requireStatus(t, resp, body, http.StatusForbidden)
	resp, body = e.request(t, http.MethodDelete, "/api/v1/media/"+itoa(third.Media.ID), alice.Token, nil)
	requireStatus(t, resp, body, http.StatusNoContent)
	removedResp, _ := fetchPublic(t, third.Media.URL)
	if removedResp.StatusCode == http.StatusOK {
		t.Fatalf("deleted unattached object is still public at %s", third.Media.URL)
	}

	orphan := e.uploadImage(t, alice.Token, 2, 2)
	if _, err := e.db.Exec(context.Background(), `UPDATE media SET created_at = now() - interval '25 hours' WHERE id = $1`, orphan.Media.ID); err != nil {
		t.Fatalf("age orphan media: %v", err)
	}
	removed, err := e.app.CleanupOrphanMedia(context.Background())
	if err != nil {
		t.Fatalf("cleanup orphan media: %v", err)
	}
	if removed != 1 {
		t.Fatalf("cleanup removed %d rows, want 1", removed)
	}
	orphanResp, _ := fetchPublic(t, orphan.Media.URL)
	if orphanResp.StatusCode == http.StatusOK {
		t.Fatalf("orphan object is still public at %s", orphan.Media.URL)
	}
	removed, err = e.app.CleanupOrphanMedia(context.Background())
	if err != nil || removed != 0 {
		t.Fatalf("second cleanup removed=%d err=%v, want 0 and nil", removed, err)
	}
	keptResp, _ := fetchPublic(t, second.Media.URL)
	if keptResp.StatusCode != http.StatusOK {
		t.Fatalf("attached object should survive cleanup, status=%d", keptResp.StatusCode)
	}

	resp, body = e.request(t, http.MethodDelete, threadPath, alice.Token, nil)
	requireStatus(t, resp, body, http.StatusNoContent)
	removedAttachedResp, _ := fetchPublic(t, second.Media.URL)
	if removedAttachedResp.StatusCode == http.StatusOK {
		t.Fatalf("attached object is still public after thread delete: %s", second.Media.URL)
	}
	resp, body = e.request(t, http.MethodDelete, "/api/v1/media/"+itoa(second.Media.ID), alice.Token, nil)
	requireStatus(t, resp, body, http.StatusNotFound)
}

func TestDeletingThreadRemovesReplyMedia(t *testing.T) {
	e := newTestEnv(t)
	alice := e.newUser(t)
	bob := e.newUser(t)

	thread := createThread(t, e, alice.Token, "Thread with a photo reply")
	replyPhoto := e.uploadImage(t, bob.Token, 3, 2)
	reply := createReply(t, e, bob.Token, thread.ID, "Photo reply", replyPhoto.Media.ID)
	if len(reply.Media) != 1 || reply.Media[0].URL != replyPhoto.Media.URL {
		t.Fatalf("reply media missing: %+v", reply)
	}

	resp, body := e.request(t, http.MethodDelete, "/api/v1/threads/"+itoa(thread.ID), alice.Token, nil)
	requireStatus(t, resp, body, http.StatusNoContent)

	publicResp, _ := fetchPublic(t, replyPhoto.Media.URL)
	if publicResp.StatusCode == http.StatusOK {
		t.Fatalf("reply photo is still public after thread delete: %s", replyPhoto.Media.URL)
	}
	var replyRows int
	if err := e.db.QueryRow(context.Background(), `SELECT count(*) FROM posts WHERE id = $1`, reply.ID).Scan(&replyRows); err != nil {
		t.Fatalf("count replies: %v", err)
	}
	if replyRows != 0 {
		t.Fatalf("reply row survived thread delete")
	}
}

func TestFeedPaginationAndAuthorFilter(t *testing.T) {
	e := newTestEnv(t)
	alice := e.newUser(t)
	bob := e.newUser(t)

	bobThreadIDs := make([]int64, 0, 2)
	for i := 0; i < 2; i++ {
		bobThreadIDs = append(bobThreadIDs, createThread(t, e, bob.Token, "Bob thread").ID)
	}
	for i := 0; i < 23; i++ {
		createThread(t, e, alice.Token, "Alice thread")
	}
	createReply(t, e, alice.Token, bobThreadIDs[1], "First reply")
	createReply(t, e, bob.Token, bobThreadIDs[1], "Second reply")

	resp, body := e.request(t, http.MethodGet, "/api/v1/threads", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	page := decodeJSONBody[threadsResponse](t, body)
	if len(page.Threads) != 20 || page.NextCursor == nil {
		t.Fatalf("first page should hold 20 threads and a cursor: len=%d cursor=%v", len(page.Threads), page.NextCursor)
	}
	for i := 1; i < len(page.Threads); i++ {
		if page.Threads[i-1].ID <= page.Threads[i].ID {
			t.Fatalf("feed is not ordered newest first at %d", i)
		}
	}

	seen := make(map[int64]bool)
	for _, thread := range page.Threads {
		seen[thread.ID] = true
	}
	nextCursor := *page.NextCursor
	for {
		resp, body = e.request(t, http.MethodGet, "/api/v1/threads?cursor="+nextCursor, "", nil)
		requireStatus(t, resp, body, http.StatusOK)
		page = decodeJSONBody[threadsResponse](t, body)
		for _, thread := range page.Threads {
			if seen[thread.ID] {
				t.Fatalf("duplicate thread %d across pages", thread.ID)
			}
			seen[thread.ID] = true
		}
		if page.NextCursor == nil {
			break
		}
		nextCursor = *page.NextCursor
	}
	if len(seen) != 25 {
		t.Fatalf("pagination returned %d unique threads, want 25", len(seen))
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?author=me", bob.Token, nil)
	requireStatus(t, resp, body, http.StatusOK)
	mine := decodeJSONBody[threadsResponse](t, body)
	if len(mine.Threads) != 2 || mine.NextCursor != nil {
		t.Fatalf("author=me should return only Bob's 2 threads: %+v", mine)
	}
	if mine.Threads[0].ID != bobThreadIDs[1] || mine.Threads[0].ReplyCount != 2 || mine.Threads[0].Author.ID != bob.User.ID {
		t.Fatalf("unexpected first own thread: %+v", mine.Threads[0])
	}
	for _, thread := range mine.Threads {
		if !thread.Owned {
			t.Fatalf("own thread should have owned=true: %+v", thread)
		}
	}

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?author=me", "", nil)
	requireStatus(t, resp, body, http.StatusUnauthorized)

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?author=someone", "", nil)
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?cursor=abc", "", nil)
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?limit=0", "", nil)
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads?limit=1", "", nil)
	requireStatus(t, resp, body, http.StatusOK)
	page = decodeJSONBody[threadsResponse](t, body)
	if len(page.Threads) != 1 || page.NextCursor == nil {
		t.Fatalf("limit=1 should return one thread and a cursor: %+v", page)
	}
}

func TestInputValidation(t *testing.T) {
	e := newTestEnv(t)
	user := e.newUser(t)

	resp, body := e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "   ", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	envelope := requireError(t, body, "validation_error")
	if envelope.Error.Fields["body"] == "" {
		t.Fatalf("missing body field error: %+v", envelope)
	}

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": strings.Repeat("a", 501), "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "validation_error")

	createThread(t, e, user.Token, strings.Repeat("é", 500))

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "null byte \x00 here", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "five photos", "media_ids": []int64{1, 2, 3, 4, 5}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	envelope = requireError(t, body, "validation_error")
	if envelope.Error.Fields["media_ids"] == "" {
		t.Fatalf("missing media_ids field error: %+v", envelope)
	}

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "duplicate", "media_ids": []int64{7, 7}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "validation_error")

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "zero", "media_ids": []int64{0}})
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads", user.Token, map[string]any{"body": "missing photo", "media_ids": []int64{999999}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	envelope = requireError(t, body, "validation_error")
	if envelope.Error.Fields["media_ids"] == "" {
		t.Fatalf("missing media_ids field error for unknown media: %+v", envelope)
	}

	thread := createThread(t, e, user.Token, "Valid thread")
	threadPath := "/api/v1/threads/" + itoa(thread.ID)

	resp, body = e.request(t, http.MethodPost, "/api/v1/threads/"+itoa(thread.ID)+"/replies", user.Token, map[string]any{"body": "", "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "validation_error")

	resp, body = e.request(t, http.MethodPatch, threadPath, user.Token, map[string]any{"body": strings.Repeat("b", 501), "media_ids": []int64{}})
	requireStatus(t, resp, body, http.StatusBadRequest)

	resp, body = e.request(t, http.MethodPatch, threadPath, user.Token, map[string]any{"body": "x", "media_ids": []int64{}, "unexpected": true})
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "invalid_json")

	req, err := http.NewRequest(http.MethodPost, e.server.URL+"/api/v1/threads", strings.NewReader("{not json"))
	if err != nil {
		t.Fatalf("build malformed request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+user.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, body = e.send(t, req)
	requireStatus(t, resp, body, http.StatusBadRequest)
	requireError(t, body, "invalid_json")

	resp, body = e.request(t, http.MethodGet, "/api/v1/threads/not-a-number", "", nil)
	requireStatus(t, resp, body, http.StatusNotFound)

	resp, body = e.request(t, http.MethodDelete, "/api/v1/replies/424242", user.Token, nil)
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "reply_not_found")

	resp, body = e.request(t, http.MethodDelete, "/api/v1/media/424242", user.Token, nil)
	requireStatus(t, resp, body, http.StatusNotFound)
	requireError(t, body, "media_not_found")
}

func TestInspectImageRejectsBadInput(t *testing.T) {
	if _, _, _, err := inspectImage([]byte("plain text")); err != errUnsupportedImage {
		t.Fatalf("inspectImage(text) error = %v, want errUnsupportedImage", err)
	}
	if _, _, _, err := inspectImage(makePNG(t, 2, 2)); err != nil {
		t.Fatalf("inspectImage(png) returned error: %v", err)
	}
}
