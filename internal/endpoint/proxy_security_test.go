package endpoint

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/shared"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/golang-jwt/jwt/v5"
)

func review2TestDB(t *testing.T) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(`CREATE TABLE kv (t TEXT NOT NULL, k TEXT NOT NULL, v TEXT NOT NULL, cat INTEGER, uat INTEGER, eat INTEGER, PRIMARY KEY (t, k))`); err != nil {
		t.Fatalf("create kv table: %v", err)
	}
	db.SetForTesting(sqlDB, t.Cleanup)
}

type review2ProxyData struct {
	EncLink    string            `json:"enc_link"`
	EncFormat  string            `json:"enc_format"`
	TunnelType config.TunnelType `json:"tunt,omitempty"`
}

func review2ProxyToken(sub, key string, expiresAt *time.Time, encFormat, encLink string) string {
	claims := core.JWTClaims[review2ProxyData]{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: "stremthru"},
		Data: &review2ProxyData{
			EncLink:    encLink,
			EncFormat:  encFormat,
			TunnelType: config.TUNNEL_TYPE_AUTO,
		},
	}
	if sub != "" {
		claims.Subject = sub
	}
	if expiresAt != nil {
		claims.ExpiresAt = jwt.NewNumericDate(*expiresAt)
	}
	token, err := core.CreateJWT(key, claims)
	if err != nil {
		panic(err)
	}
	return token
}

func review2ProxyRequest(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v0/proxy/token", nil)
	req.SetPathValue("token", token)
	rr := httptest.NewRecorder()
	shared.RootServerContext(http.HandlerFunc(handleProxyLinkAccess)).ServeHTTP(rr, req)
	return rr
}

func TestProxyLinkAccessRejectsForgedTokens(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	encLink, err := core.Encrypt("", "http://127.0.0.1:9/internal")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	unknown := review2ProxyToken("no-such-user", "", &exp, core.EncryptionFormat, encLink)

	cases := []struct {
		name   string
		token  string
		status int
	}{
		{"malformed", "not-a-token", http.StatusBadRequest},
		{"unknown-sub", unknown, http.StatusUnauthorized},
		{"invalid-base64-prefix", "base64.!!!", http.StatusUnauthorized},
		{"base64-unknown-user", "base64." + util.Base64Encode(`{"u":"no-such-user","v":"http://127.0.0.1:9/"}`), http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rr := review2ProxyRequest(t, tc.token)
			if rr.Code != tc.status {
				t.Fatalf("status = %d, want %d", rr.Code, tc.status)
			}
			if strings.Contains(rr.Body.String(), tc.token) {
				t.Fatal("response echoes the token")
			}
		})
	}
}

func TestProxyLinkAccessValidToken(t *testing.T) {
	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}
	review2TestDB(t)

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("PROXY-OK"))
	}))
	defer target.Close()

	exp := time.Now().Add(time.Hour)

	encLink, err := core.Encrypt(password, target.URL)
	if err != nil {
		t.Fatalf("encrypt link: %v", err)
	}
	rr := review2ProxyRequest(t, review2ProxyToken(user, password, &exp, core.EncryptionFormat, encLink))
	if rr.Code != http.StatusOK {
		t.Fatalf("encrypted link status = %d, want 200", rr.Code)
	}
	if rr.Body.String() != "PROXY-OK" {
		t.Fatalf("unexpected body")
	}

	base64Link := util.Base64Encode(target.URL)
	rr = review2ProxyRequest(t, review2ProxyToken(user, password, &exp, "base64", base64Link))
	if rr.Code != http.StatusOK {
		t.Fatalf("base64 link status = %d, want 200", rr.Code)
	}
	if rr.Body.String() != "PROXY-OK" {
		t.Fatalf("unexpected body")
	}
}
