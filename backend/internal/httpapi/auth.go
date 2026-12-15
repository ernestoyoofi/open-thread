package httpapi

import (
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

var (
	errNoToken   = errors.New("no token")
	errBadToken  = errors.New("invalid token")
	identityAdj  = []string{"amber", "brisk", "calm", "clever", "coral", "dusty", "eager", "faint", "gentle", "humble", "ivory", "jolly", "keen", "little", "mellow", "nimble", "quiet", "rapid", "soft", "tidy", "velvet", "witty"}
	identityNoun = []string{"acorn", "badger", "cedar", "dune", "ember", "finch", "grove", "heron", "iris", "juniper", "kite", "lantern", "meadow", "otter", "pebble", "quill", "river", "sparrow", "thistle", "willow"}
)

func (a *App) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	token, err := randomToken()
	if err != nil {
		writeInternalError(w, a, "create session token", err)
		return
	}
	hash := hashToken(token)

	for attempt := 0; attempt < 12; attempt++ {
		handle, displayName := randomIdentity()
		var user User
		err := a.db.QueryRow(r.Context(), `
			INSERT INTO users (handle, display_name, token_hash)
			VALUES ($1, $2, $3)
			ON CONFLICT (handle) DO NOTHING
			RETURNING id, handle, display_name`,
			handle, displayName, hash,
		).Scan(&user.ID, &user.Handle, &user.DisplayName)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			writeInternalError(w, a, "insert anonymous user", err)
			return
		}
		writeJSON(w, http.StatusCreated, sessionResponse{User: user, Token: token})
		return
	}
	writeError(w, http.StatusServiceUnavailable, "identity_unavailable", "Could not reserve an anonymous identity. Please try again.")
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, meResponse{User: *viewerFrom(r.Context())})
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := a.authenticate(r)
		if err != nil {
			writeAuthError(w, err)
			return
		}
		next(w, withViewer(r, user))
	}
}

func (a *App) optionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			next(w, r)
			return
		}
		user, err := a.authenticate(r)
		if err != nil {
			writeAuthError(w, err)
			return
		}
		next(w, withViewer(r, user))
	}
}

func (a *App) authenticate(r *http.Request) (*User, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return nil, errNoToken
	}
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return nil, errBadToken
	}
	token = strings.TrimSpace(token)

	var user User
	err := a.db.QueryRow(r.Context(), `
		SELECT id, handle, display_name FROM users WHERE token_hash = $1`,
		hashToken(token),
	).Scan(&user.ID, &user.Handle, &user.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errBadToken
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func writeAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, errNoToken) || errors.Is(err, errBadToken) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Send a valid anonymous session token in the Authorization header.")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", "Could not verify the session.")
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := cryptorand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func randomHex(byteCount int) (string, error) {
	buf := make([]byte, byteCount)
	if _, err := cryptorand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func randomIdentity() (handle, displayName string) {
	adjective := identityAdj[rand.IntN(len(identityAdj))]
	noun := identityNoun[rand.IntN(len(identityNoun))]
	number := rand.IntN(9000) + 1000
	handle = fmt.Sprintf("%s-%s-%d", adjective, noun, number)
	displayName = capitalize(adjective) + " " + capitalize(noun)
	return handle, displayName
}

func capitalize(word string) string {
	runes := []rune(word)
	if len(runes) == 0 {
		return word
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
