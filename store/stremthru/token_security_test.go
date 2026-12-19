package stremthru

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

const review2NewzID = "0123456789abcdef0123456789abcdef"
const review2NewzPath = "/private-content.mkv"

func review2NewzClaims(sub, encKey string, expiresAt *time.Time) core.JWTClaims[newzStreamTokenData] {
	encLink, err := core.Encrypt(encKey, LockedFileLink("").Create(review2NewzID, review2NewzPath))
	if err != nil {
		panic(err)
	}
	claims := core.JWTClaims[newzStreamTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: "stremthru"},
		Data: &newzStreamTokenData{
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

func review2Sign(t *testing.T, method jwt.SigningMethod, claims jwt.Claims, key any) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func review2APIError(t *testing.T, err error) *core.APIError {
	t.Helper()
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected typed API error, got %T", err)
	}
	return apiErr
}

func TestUnwrapNewzStreamTokenRejectsForgedTokens(t *testing.T) {
	exp := time.Now().Add(time.Hour)

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	cases := []struct {
		name   string
		token  string
		status int
	}{
		{
			name:   "unknown-sub-empty-key",
			token:  review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims("no-such-user", "", &exp), []byte("")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "unknown-sub-arbitrary-key",
			token:  review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims("no-such-user", "attacker-key", &exp), []byte("attacker-key")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "empty-sub-empty-key",
			token:  review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims("", "", &exp), []byte("")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "missing-sub-empty-key",
			token:  review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims("", "", nil), []byte("")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "unknown-sub-hs384",
			token:  review2Sign(t, jwt.SigningMethodHS384, review2NewzClaims("no-such-user", "", &exp), []byte("")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "unknown-sub-hs512",
			token:  review2Sign(t, jwt.SigningMethodHS512, review2NewzClaims("no-such-user", "", &exp), []byte("")),
			status: http.StatusUnauthorized,
		},
		{
			name:   "alg-none",
			token:  review2Sign(t, jwt.SigningMethodNone, review2NewzClaims("no-such-user", "", &exp), jwt.UnsafeAllowNoneSignatureType),
			status: http.StatusUnauthorized,
		},
		{
			name:   "alg-rs256",
			token:  review2Sign(t, jwt.SigningMethodRS256, review2NewzClaims("no-such-user", "", &exp), rsaKey),
			status: http.StatusUnauthorized,
		},
		{
			name:   "malformed-not-a-token",
			token:  "not-a-token",
			status: http.StatusBadRequest,
		},
		{
			name:   "malformed-two-segments",
			token:  "eyJhbGciOiJIUzI1NiJ9.e30",
			status: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := UnwrapNewzStreamToken(tc.token)
			if err == nil {
				t.Fatal("forged token accepted")
			}
			apiErr := review2APIError(t, err)
			if apiErr.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", apiErr.StatusCode, tc.status)
			}
		})
	}
}

func TestUnwrapNewzStreamTokenUnknownUserBeforeSignature(t *testing.T) {
	// A wrong signature must still report the unknown subject, proving the
	// key lookup rejects the subject before the HMAC check runs.
	token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims("no-such-user", "", nil), []byte("wrong-key"))
	_, _, _, err := UnwrapNewzStreamToken(token)
	if err == nil {
		t.Fatal("forged token accepted")
	}
	apiErr := review2APIError(t, err)
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
	}
	if !errors.Is(err, jwt.ErrTokenInvalidClaims) {
		t.Fatalf("err = %v, want unknown subject (ErrTokenInvalidClaims) before signature check", err)
	}
}

func TestUnwrapNewzStreamTokenValidTokens(t *testing.T) {
	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}

	exp := time.Now().Add(time.Hour)
	t.Run("valid", func(t *testing.T) {
		token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims(user, password, &exp), []byte(password))
		gotUser, id, path, err := UnwrapNewzStreamToken(token)
		if err != nil {
			t.Fatalf("valid token rejected: %v", err)
		}
		if gotUser != user || id != review2NewzID || path != review2NewzPath {
			t.Fatalf("unexpected token payload")
		}
	})

	t.Run("without-exp-rejected", func(t *testing.T) {
		token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims(user, password, nil), []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("token without exp accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("exp-beyond-max-rejected", func(t *testing.T) {
		far := time.Now().Add(config.TokenMaxLifetime + time.Hour)
		token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims(user, password, &far), []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("token beyond max lifetime accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("exp-at-max-accepted", func(t *testing.T) {
		atMax := time.Now().Add(config.TokenMaxLifetime)
		token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims(user, password, &atMax), []byte(password))
		if _, _, _, err := UnwrapNewzStreamToken(token); err != nil {
			t.Fatalf("token at max lifetime rejected: %v", err)
		}
	})

	t.Run("expired", func(t *testing.T) {
		past := time.Now().Add(-time.Hour)
		token := review2Sign(t, jwt.SigningMethodHS256, review2NewzClaims(user, password, &past), []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("expired token accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("hs384-rejected", func(t *testing.T) {
		token := review2Sign(t, jwt.SigningMethodHS384, review2NewzClaims(user, password, &exp), []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("hs384 token accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("header-key-injection", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, review2NewzClaims(user, password, &exp))
		token.Header["kid"] = "attacker-key"
		token.Header["jku"] = "http://127.0.0.1:9/keys"
		signed, err := token.SignedString([]byte("attacker-key"))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}
		_, _, _, err = UnwrapNewzStreamToken(signed)
		if err == nil {
			t.Fatal("token with injected key headers accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("missing-data", func(t *testing.T) {
		claims := core.JWTClaims[newzStreamTokenData]{
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "stremthru",
				Subject:   user,
				ExpiresAt: jwt.NewNumericDate(exp),
			},
		}
		token := review2Sign(t, jwt.SigningMethodHS256, claims, []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("token without data accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("tampered-ciphertext", func(t *testing.T) {
		claims := review2NewzClaims(user, password, &exp)
		claims.Data.EncLink = "AAAA"
		token := review2Sign(t, jwt.SigningMethodHS256, claims, []byte(password))
		_, _, _, err := UnwrapNewzStreamToken(token)
		if err == nil {
			t.Fatal("token with tampered ciphertext accepted")
		}
		if apiErr := review2APIError(t, err); apiErr.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
		}
	})
}
