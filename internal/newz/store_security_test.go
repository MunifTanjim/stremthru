package newz

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/shared"
	"github.com/MunifTanjim/stremthru/store/stremthru"
	"github.com/golang-jwt/jwt/v5"
)

type review2NewzTokenData struct {
	EncLink   string `json:"enc_link"`
	EncFormat string `json:"enc_format"`
}

func review2NewzDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	_, err = sqlDB.Exec(`CREATE TABLE nzb_info (
		id TEXT, hash TEXT, name TEXT, size INTEGER, file_count INTEGER,
		password TEXT, url TEXT, files TEXT, streamable INTEGER, user TEXT,
		date INTEGER, status TEXT, indexer_id INTEGER, inspection_meta TEXT,
		cat INTEGER, uat INTEGER
	)`)
	if err != nil {
		t.Fatalf("create nzb_info table: %v", err)
	}
	db.SetForTesting(sqlDB, t.Cleanup)
	return sqlDB
}

func review2NewzToken(t *testing.T, sub, password, id, path string, expiresAt *time.Time) string {
	t.Helper()
	encLink, err := core.Encrypt(password, stremthru.LockedFileLink("").Create(id, path))
	if err != nil {
		t.Fatalf("encrypt link: %v", err)
	}
	claims := core.JWTClaims[review2NewzTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: "stremthru"},
		Data:             &review2NewzTokenData{EncLink: encLink, EncFormat: core.EncryptionFormat},
	}
	if sub != "" {
		claims.Subject = sub
	}
	if expiresAt != nil {
		claims.ExpiresAt = jwt.NewNumericDate(*expiresAt)
	}
	token, err := core.CreateJWT(password, claims)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}
	return token
}

func review2NewzStreamRequest(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v0/store/newz/stream/token/file.mkv", nil)
	req.SetPathValue("token", token)
	rr := httptest.NewRecorder()
	shared.RootServerContext(http.HandlerFunc(handleStoreNewzStreamFile)).ServeHTTP(rr, req)
	return rr
}

func TestNewzStreamRejectsForgedAndExpiredTokens(t *testing.T) {
	review2NewzDB(t)
	exp := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)

	t.Run("malformed", func(t *testing.T) {
		rr := review2NewzStreamRequest(t, "not-a-token")
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
		}
	})

	t.Run("unknown-sub", func(t *testing.T) {
		token := review2NewzToken(t, "no-such-user", "", "hash-a", "/file.mkv", &exp)
		rr := review2NewzStreamRequest(t, token)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rr.Code, http.StatusUnauthorized)
		}
	})

	t.Run("expired", func(t *testing.T) {
		user := "reviewuser"
		password := config.Auth.GetPassword(user)
		if password == "" {
			t.Skip("reviewuser not configured")
		}
		token := review2NewzToken(t, user, password, "hash-a", "/file.mkv", &past)
		rr := review2NewzStreamRequest(t, token)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rr.Code, http.StatusUnauthorized)
		}
	})
}

func TestNewzStreamRejectsOtherUsersContent(t *testing.T) {
	sqlDB := review2NewzDB(t)
	_, err := sqlDB.Exec(`INSERT INTO nzb_info
		(id, hash, name, size, file_count, password, url, files, streamable, user, date, status, indexer_id, inspection_meta, cat, uat)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"id-b", "hash-b", "name", 1, 1, "", "http://127.0.0.1:9/nzb", "[]", 1, "user-b", 0, "downloaded", nil, "null", 0, 0)
	if err != nil {
		t.Fatalf("insert nzb_info: %v", err)
	}

	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}
	token := review2NewzToken(t, user, password, "hash-b", "/file.mkv", ptrTime(time.Now().Add(time.Hour)))
	rr := review2NewzStreamRequest(t, token)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}

	missing := review2NewzToken(t, user, password, "hash-missing", "/file.mkv", ptrTime(time.Now().Add(time.Hour)))
	rr = review2NewzStreamRequest(t, missing)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("missing hash status = %d, want %d", rr.Code, http.StatusNotFound)
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
