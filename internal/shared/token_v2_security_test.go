package shared

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

func v2ConfiguredUser(t *testing.T) (string, string) {
	t.Helper()
	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}
	return user, password
}

func v2TokenFromLink(t *testing.T, link string) string {
	t.Helper()
	_, rest, ok := strings.Cut(link, "/v0/proxy/")
	if !ok {
		t.Fatalf("not a proxy link")
	}
	token, _, _ := strings.Cut(rest, "/")
	return token
}

func v2ExpOf(t *testing.T, token, password string) time.Time {
	t.Helper()
	claims := &core.JWTClaims[proxyLinkTokenData]{}
	if _, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return []byte(password), nil }); err != nil {
		t.Fatalf("parse issued token: %v", err)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("issued token has no exp")
	}
	return claims.ExpiresAt.Time
}

// (1) a valid legacy credential no longer works, and the format is never issued.
func TestV2Base64FormatRejectedEvenWithValidCredentials(t *testing.T) {
	user, password := v2ConfiguredUser(t)
	review2ProxyRejected(t, review2ProxyBase64Token(t, user+":"+password, review2ProxyTarget), http.StatusUnauthorized)
}

func TestV2CreateProxyLinkNeverIssuesBase64AndAlwaysSetsExp(t *testing.T) {
	user, password := v2ConfiguredUser(t)
	r := httptest.NewRequest(http.MethodGet, "http://stremthru.test/", nil)
	cases := []struct {
		name      string
		expiresIn time.Duration
		encrypt   bool
		want      time.Duration
	}{
		{"no-exp-plain", 0, false, config.TokenMaxLifetime},
		{"no-exp-encrypted", 0, true, config.TokenMaxLifetime},
		{"beyond-max-clamped", config.TokenMaxLifetime * 10, false, config.TokenMaxLifetime},
		{"short-kept", time.Hour, true, time.Hour},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			link, err := CreateProxyLink(r, review2ProxyTarget, map[string]string{"X-A": "b"}, config.TUNNEL_TYPE_AUTO, tc.expiresIn, user, password, tc.encrypt, "f.mkv")
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			token := v2TokenFromLink(t, link)
			if strings.HasPrefix(token, "base64.") || strings.Contains(link, password) {
				t.Fatal("legacy token or password in link")
			}
			if d := time.Until(v2ExpOf(t, token, password)) - tc.want; d > time.Minute || d < -time.Minute {
				t.Fatalf("exp off by %s", d)
			}
			gotUser, gotLink, headers, _, err := UnwrapProxyLinkToken(token)
			if err != nil {
				t.Fatalf("issued token rejected: %v", err)
			}
			if gotUser != user || gotLink != review2ProxyTarget || headers["X-A"] != "b" {
				t.Fatal("unexpected payload")
			}
		})
	}
}

// (2) exp is mandatory and capped for proxy JWTs.
func TestV2ProxyJWTExpRequiredAndCapped(t *testing.T) {
	user, password := v2ConfiguredUser(t)
	t.Run("missing-exp", func(t *testing.T) {
		token := review2ProxySign(t, jwt.SigningMethodHS256, review2ProxyClaims(user, password, nil), []byte(password))
		review2ProxyRejected(t, token, http.StatusUnauthorized)
	})
	t.Run("beyond-max", func(t *testing.T) {
		far := time.Now().Add(config.TokenMaxLifetime + time.Hour)
		token := review2ProxySign(t, jwt.SigningMethodHS256, review2ProxyClaims(user, password, &far), []byte(password))
		review2ProxyRejected(t, token, http.StatusUnauthorized)
	})
	t.Run("at-max", func(t *testing.T) {
		atMax := time.Now().Add(config.TokenMaxLifetime)
		token := review2ProxySign(t, jwt.SigningMethodHS256, review2ProxyClaims(user, password, &atMax), []byte(password))
		if _, _, _, _, err := UnwrapProxyLinkToken(token); err != nil {
			t.Fatalf("token at max rejected: %v", err)
		}
	})
}
