package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nekogravitycat/linkhub/internal/links"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doJSON(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(method, path, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func postUnlock(r *gin.Engine, slug, password string) *httptest.ResponseRecorder {
	return doJSON(r, "POST", "/redirect/"+slug+"/unlock", map[string]string{"password": password})
}

func unlockedURL(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		URL string `json:"url"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body.URL
}

func getLinkJSON(t *testing.T, r *gin.Engine, slug string) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links/"+slug, nil)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func TestHTTP_LockedLink(t *testing.T) {
	if testPool == nil {
		t.Skip("Postgres test pool not initialized")
	}

	r := setupRouter()
	target := "https://secret.example.org/path"

	newLocked := func(t *testing.T, name, password string) string {
		slug := "lock-" + name + "-" + time.Now().Format("150405000000")
		w := doJSON(r, "POST", "/links", map[string]string{"slug": slug, "url": target, "password": password})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		return slug
	}

	for _, method := range []string{"GET", "HEAD"} {
		t.Run(method+" redirects to the unlock page without revealing target", func(t *testing.T) {
			slug := newLocked(t, strings.ToLower(method), "pw")
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(method, "/redirect/"+slug, nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusFound, w.Code)
			assert.Equal(t, "/_/unlock/"+slug, w.Header().Get("Location"))
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			assert.NotContains(t, w.Body.String(), "secret.example.org")
		})
	}

	t.Run("Correct password returns target", func(t *testing.T) {
		slug := newLocked(t, "ok", "1234")
		w := postUnlock(r, slug, "1234")

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, target, unlockedURL(t, w))
		assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	})

	t.Run("Wrong password is rejected and counted", func(t *testing.T) {
		slug := newLocked(t, "bad", "right")
		for range 2 {
			w := postUnlock(r, slug, "wrong")
			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			assert.NotContains(t, w.Body.String(), "secret.example.org")
		}

		body := getLinkJSON(t, r, slug)
		assert.Equal(t, true, body["is_locked"])
		assert.EqualValues(t, 2, body["failed_unlocks_24h"])
		assert.NotNil(t, body["last_failed_unlock_at"])
	})

	t.Run("Password is ignored in query string", func(t *testing.T) {
		slug := newLocked(t, "query", "pw")
		w := doJSON(r, "POST", "/redirect/"+slug+"/unlock?password=pw", map[string]string{})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Non-JSON content types are rejected", func(t *testing.T) {
		// A cross-site HTML form can send these without a CORS preflight.
		slug := newLocked(t, "ctype", "pw")
		for _, ct := range []string{"text/plain", "application/x-www-form-urlencoded", ""} {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/redirect/"+slug+"/unlock", strings.NewReader(`{"password":"pw"}`))
			if ct != "" {
				req.Header.Set("Content-Type", ct)
			}
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusUnsupportedMediaType, w.Code, ct)
			assert.NotContains(t, w.Body.String(), "secret.example.org")
		}
	})

	t.Run("Admin API never exposes the hash", func(t *testing.T) {
		slug := newLocked(t, "nohash", "pw")
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/links/"+slug, nil)
		r.ServeHTTP(w, req)
		assert.NotContains(t, w.Body.String(), "argon2")
		assert.NotContains(t, w.Body.String(), "password")

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("GET", "/links?keyword="+slug, nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotContains(t, w.Body.String(), "argon2")
		assert.Contains(t, w.Body.String(), `"is_locked":true`)
	})

	t.Run("Stored value is a hash, not plaintext", func(t *testing.T) {
		slug := newLocked(t, "stored", "plain-secret")
		link, err := links.NewRepository(testPool).GetBySlug(context.Background(), slug)
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(link.PasswordHash, "$argon2id$"))
		assert.NotContains(t, link.PasswordHash, "plain-secret")
	})

	t.Run("PATCH changes and removes the password", func(t *testing.T) {
		slug := newLocked(t, "patch", "old")
		postUnlock(r, slug, "nope") // one failure, should reset on change

		w := doJSON(r, "PATCH", "/links/"+slug, map[string]string{"password": "new"})
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, http.StatusUnauthorized, postUnlock(r, slug, "old").Code)
		assert.Equal(t, http.StatusOK, postUnlock(r, slug, "new").Code)

		// The "old" attempt after the change is the only failure counted.
		assert.EqualValues(t, 1, getLinkJSON(t, r, slug)["failed_unlocks_24h"])

		w = doJSON(r, "PATCH", "/links/"+slug, map[string]string{"password": ""})
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, false, getLinkJSON(t, r, slug)["is_locked"])

		w = httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/redirect/"+slug, nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusFound, w.Code)
		assert.Equal(t, target, w.Header().Get("Location"))
	})

	t.Run("PATCH without password keeps the lock", func(t *testing.T) {
		slug := newLocked(t, "keep", "pw")
		w := doJSON(r, "PATCH", "/links/"+slug, map[string]bool{"is_active": true})
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, true, getLinkJSON(t, r, slug)["is_locked"])
	})

	t.Run("POST to inactive or missing link is 404", func(t *testing.T) {
		slug := newLocked(t, "inactive", "pw")
		w := doJSON(r, "PATCH", "/links/"+slug, map[string]bool{"is_active": false})
		require.Equal(t, http.StatusOK, w.Code)

		assert.Equal(t, http.StatusNotFound, postUnlock(r, slug, "pw").Code)
		assert.Equal(t, http.StatusNotFound, postUnlock(r, "does-not-exist", "pw").Code)
	})

	t.Run("Unlocked link stays a plain redirect", func(t *testing.T) {
		slug := "lock-none-" + time.Now().Format("150405000000")
		w := doJSON(r, "POST", "/links", map[string]string{"slug": slug, "url": target})
		require.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, false, getLinkJSON(t, r, slug)["is_locked"])
	})
}
