package stremthru

import (
	"net/http"
	"testing"

	"github.com/MunifTanjim/stremthru/core"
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
