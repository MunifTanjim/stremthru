package shared

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/golang-jwt/jwt/v5"
)

const review2ProxyTarget = "http://127.0.0.1:9/internal"

func review2ProxyClaims(sub, encKey string, expiresAt *time.Time) core.JWTClaims[proxyLinkTokenData] {
	encLink, err := core.Encrypt(encKey, review2ProxyTarget)
	if err != nil {
		panic(err)
	}
	claims := core.JWTClaims[proxyLinkTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: "stremthru"},
		Data: &proxyLinkTokenData{
			EncLink:   encLink,
			EncFormat: core.EncryptionFormat,
		},
	}
	if sub != "" {
		claims.Subject = sub
	}
	if expiresAt != nil {
		claims.ExpiresAt = jwt.NewNumericDate(*expiresAt)
	}
	return claims
}

func review2ProxySign(t *testing.T, method jwt.SigningMethod, claims jwt.Claims, key any) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func review2ProxyBase64Token(t *testing.T, userPassword, value string) string {
	t.Helper()
	blob, err := json.Marshal(proxyLinkData{User: userPassword, Value: value})
	if err != nil {
		t.Fatalf("marshal link: %v", err)
	}
	return "base64." + util.Base64EncodeByte(blob)
}

func review2ProxyAPIError(t *testing.T, err error) *core.APIError {
	t.Helper()
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected typed API error, got %T", err)
	}
	return apiErr
}

func review2ProxyRejected(t *testing.T, token string, status int) {
	t.Helper()
	_, _, _, _, err := UnwrapProxyLinkToken(token)
	if err == nil {
		t.Fatal("token accepted")
	}
	if apiErr := review2ProxyAPIError(t, err); apiErr.StatusCode != status {
		t.Fatalf("status = %d, want %d", apiErr.StatusCode, status)
	}
}

func TestUnwrapProxyLinkTokenRejectsForgedTokens(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	claims := review2ProxyClaims("no-such-user", "", &exp)

	t.Run("unknown-sub-empty-key", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodHS256, claims, []byte("")), http.StatusUnauthorized)
	})
	t.Run("empty-sub-empty-key", func(t *testing.T) {
		empty := review2ProxyClaims("", "", &exp)
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodHS256, empty, []byte("")), http.StatusUnauthorized)
	})
	t.Run("no-sub-no-exp-empty-key", func(t *testing.T) {
		empty := review2ProxyClaims("", "", nil)
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodHS256, empty, []byte("")), http.StatusUnauthorized)
	})
	t.Run("unknown-sub-hs384", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodHS384, claims, []byte("")), http.StatusUnauthorized)
	})
	t.Run("unknown-sub-hs512", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodHS512, claims, []byte("")), http.StatusUnauthorized)
	})
	t.Run("alg-none", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxySign(t, jwt.SigningMethodNone, claims, jwt.UnsafeAllowNoneSignatureType), http.StatusUnauthorized)
	})
	t.Run("malformed", func(t *testing.T) {
		review2ProxyRejected(t, "not-a-token", http.StatusBadRequest)
	})
}

func TestUnwrapProxyLinkTokenBase64Format(t *testing.T) {
	t.Run("unknown-user", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, "no-such-user", review2ProxyTarget), http.StatusUnauthorized)
	})
	t.Run("unknown-user-with-password", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, "no-such-user:any", review2ProxyTarget), http.StatusUnauthorized)
	})
	t.Run("empty-password", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, "reviewuser", review2ProxyTarget), http.StatusUnauthorized)
	})
	t.Run("missing-colon", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, "reviewuser", review2ProxyTarget), http.StatusUnauthorized)
	})
	t.Run("invalid-base64", func(t *testing.T) {
		review2ProxyRejected(t, "base64.!!!", http.StatusUnauthorized)
	})
	t.Run("invalid-json", func(t *testing.T) {
		review2ProxyRejected(t, "base64."+util.Base64Encode("not-json"), http.StatusUnauthorized)
	})
}

func TestUnwrapProxyLinkTokenConfiguredUser(t *testing.T) {
	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}
	exp := time.Now().Add(time.Hour)

	t.Run("valid-jwt", func(t *testing.T) {
		token := review2ProxySign(t, jwt.SigningMethodHS256, review2ProxyClaims(user, password, &exp), []byte(password))
		gotUser, link, _, _, err := UnwrapProxyLinkToken(token)
		if err != nil {
			t.Fatalf("valid token rejected: %v", err)
		}
		if gotUser != user || link != review2ProxyTarget {
			t.Fatal("unexpected token payload")
		}
	})

	t.Run("legacy-base64-rejected", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, user+":"+password, review2ProxyTarget), http.StatusUnauthorized)
	})

	t.Run("expired", func(t *testing.T) {
		past := time.Now().Add(-time.Hour)
		token := review2ProxySign(t, jwt.SigningMethodHS256, review2ProxyClaims(user, password, &past), []byte(password))
		review2ProxyRejected(t, token, http.StatusUnauthorized)
	})

	t.Run("hs384-rejected", func(t *testing.T) {
		token := review2ProxySign(t, jwt.SigningMethodHS384, review2ProxyClaims(user, password, &exp), []byte(password))
		review2ProxyRejected(t, token, http.StatusUnauthorized)
	})

	t.Run("wrong-base64-password", func(t *testing.T) {
		review2ProxyRejected(t, review2ProxyBase64Token(t, user+":wrong", review2ProxyTarget), http.StatusUnauthorized)
	})

	t.Run("header-key-injection", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, review2ProxyClaims(user, password, &exp))
		token.Header["kid"] = "attacker-key"
		token.Header["jku"] = "http://127.0.0.1:9/keys"
		signed, err := token.SignedString([]byte("attacker-key"))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}
		review2ProxyRejected(t, signed, http.StatusUnauthorized)
	})

	t.Run("missing-data", func(t *testing.T) {
		claims := core.JWTClaims[proxyLinkTokenData]{
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "stremthru",
				Subject:   user,
				ExpiresAt: jwt.NewNumericDate(exp),
			},
		}
		token := review2ProxySign(t, jwt.SigningMethodHS256, claims, []byte(password))
		review2ProxyRejected(t, token, http.StatusUnauthorized)
	})

	t.Run("tampered-ciphertext", func(t *testing.T) {
		claims := review2ProxyClaims(user, password, &exp)
		claims.Data.EncLink = "AAAA"
		token := review2ProxySign(t, jwt.SigningMethodHS256, claims, []byte(password))
		review2ProxyRejected(t, token, http.StatusBadRequest)
	})
}
