package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"open-thread/backend/internal/config"
	"open-thread/backend/internal/storage"
)

type viewerKey struct{}

type App struct {
	cfg     config.Config
	db      *pgxpool.Pool
	objects *storage.Store
	logger  *slog.Logger
	handler http.Handler
}

func New(cfg config.Config, db *pgxpool.Pool, objects *storage.Store, logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	app := &App{cfg: cfg, db: db, objects: objects, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/healthz", app.handleHealth)
	mux.HandleFunc("POST /api/v1/session", app.handleCreateSession)
	mux.HandleFunc("GET /api/v1/me", app.requireAuth(app.handleMe))
	mux.HandleFunc("GET /api/v1/threads", app.optionalAuth(app.handleListThreads))
	mux.HandleFunc("POST /api/v1/threads", app.requireAuth(app.handleCreateThread))
	mux.HandleFunc("GET /api/v1/threads/{id}", app.optionalAuth(app.handleGetThread))
	mux.HandleFunc("PATCH /api/v1/threads/{id}", app.requireAuth(app.handleUpdateThread))
	mux.HandleFunc("DELETE /api/v1/threads/{id}", app.requireAuth(app.handleDeleteThread))
	mux.HandleFunc("POST /api/v1/threads/{id}/replies", app.requireAuth(app.handleCreateReply))
	mux.HandleFunc("PATCH /api/v1/replies/{id}", app.requireAuth(app.handleUpdateReply))
	mux.HandleFunc("DELETE /api/v1/replies/{id}", app.requireAuth(app.handleDeleteReply))
	mux.HandleFunc("POST /api/v1/media", app.requireAuth(app.handleUploadMedia))
	mux.HandleFunc("DELETE /api/v1/media/{id}", app.requireAuth(app.handleDeleteMedia))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "That API route does not exist.")
	})

	app.handler = app.recoverPanics(app.logRequests(app.cors(mux)))
	return app
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.handler.ServeHTTP(w, r)
}

func (a *App) cors(next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(a.cfg.CORSAllowedOrigins))
	for _, origin := range a.cfg.CORSAllowedOrigins {
		allowed[origin] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (a *App) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		a.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", time.Since(started).Round(time.Millisecond),
		)
	})
}

func (a *App) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				a.logger.Error("panic", "error", recovered, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong on our side.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := http.StatusOK
	overall := "ok"
	database := "ok"
	storageStatus := "ok"

	if err := a.db.Ping(ctx); err != nil {
		a.logger.Error("health check: database", "error", err)
		database = "unavailable"
		status = http.StatusServiceUnavailable
		overall = "degraded"
	}
	if err := a.objects.Health(ctx); err != nil {
		a.logger.Error("health check: storage", "error", err)
		storageStatus = "unavailable"
		status = http.StatusServiceUnavailable
		overall = "degraded"
	}
	writeJSON(w, status, map[string]string{
		"status":   overall,
		"database": database,
		"storage":  storageStatus,
	})
}

func viewerFrom(ctx context.Context) *User {
	user, _ := ctx.Value(viewerKey{}).(*User)
	return user
}

func withViewer(r *http.Request, user *User) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), viewerKey{}, user))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{Error: apiError{Code: code, Message: message}})
}

func writeValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusBadRequest, errorEnvelope{Error: apiError{
		Code:    "validation_error",
		Message: "Check the highlighted fields and try again.",
		Fields:  fields,
	}})
}

func writeInternalError(w http.ResponseWriter, a *App, operation string, err error) {
	a.logger.Error(operation, "error", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong on our side.")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
