package stremthru

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

func TestUnwrapNewzStreamTokenRejectsUnknownSubject(t *testing.T) {
	encLink, err := core.Encrypt("", string(LockedFileLink("").Create("nzb-hash", "file.mkv")))
	if err != nil {
		t.Fatal(err)
	}
	token, err := core.CreateJWT("", core.JWTClaims[newzStreamTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "unknown-user"},
		Data:             &newzStreamTokenData{EncLink: encLink},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, err = UnwrapNewzStreamToken(token)
	if err == nil {
		t.Fatal("expected forged token to be rejected")
	}
	if apiErr, ok := err.(*core.APIError); !ok || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 api error, got: %v", err)
	}
}

// testAuthUser returns a configured user and password. Without STREMTHRU_AUTH
// the config generates a random admin user, which is only reachable through
// unexported fields.
func testAuthUser(t *testing.T) (user, password string) {
	t.Helper()
	v := reflect.ValueOf(config.Auth)
	for _, field := range []string{"user_pass", "admin_pass"} {
		iter := v.FieldByName(field).MapRange()
		for iter.Next() {
			user := iter.Key().String()
			if password := config.Auth.GetPassword(user); password != "" {
				return user, password
			}
		}
	}
	t.Fatal("no configured user")
	return "", ""
}

func TestUnwrapNewzStreamTokenCachedEntryRespectsExpiry(t *testing.T) {
	user, password := testAuthUser(t)

	encLink, err := core.Encrypt(password, LockedFileLink("").Create("nzb-hash", "file.mkv"))
	if err != nil {
		t.Fatal(err)
	}
	token, err := core.CreateJWT(password, core.JWTClaims[newzStreamTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Second)),
		},
		Data: &newzStreamTokenData{EncLink: encLink, EncFormat: core.EncryptionFormat},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, id, _, err := UnwrapNewzStreamToken(token); err != nil || id != "nzb-hash" {
		t.Fatalf("expected valid token, got id: %q, err: %v", id, err)
	}

	// exp is truncated to the second, so it is at most 2s from now
	time.Sleep(2*time.Second + 50*time.Millisecond)

	if _, _, _, err := UnwrapNewzStreamToken(token); err == nil {
		t.Fatal("expired token must not be served from cache")
	}
}
