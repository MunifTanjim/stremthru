package core

import (
	"errors"

	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"net/http"
	"time"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/golang-jwt/jwt/v5"
)

const EncryptionFormat = "AES-GCM-256"

func derive32ByteKey(secret string) []byte {
	hash := sha256.Sum256([]byte(secret))
	return hash[:]
}

func Encrypt(secret, value string) (string, error) {
	key := derive32ByteKey(secret)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	nonce_and_ciphertext := aesGCM.Seal(nonce, nonce, []byte(value), nil)

	return util.Base64EncodeByte(nonce_and_ciphertext), nil
}

func Decrypt(secret, value string) (string, error) {
	key := derive32ByteKey(secret)

	nonce_and_ciphertext, err := util.Base64DecodeToByte(value)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(nonce_and_ciphertext) < nonceSize {
		return "", errors.New("malformed ciphertext")
	}
	nonce, ciphertext := nonce_and_ciphertext[:nonceSize], nonce_and_ciphertext[nonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

type JWTClaims[T any] struct {
	jwt.RegisteredClaims
	Data *T `json:"data,omitempty"`
}

func CreateJWT[T any](secret string, claims JWTClaims[T]) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func NewMalformedTokenError(cause error) *APIError {
	rerr := NewAPIError("malformed token")
	rerr.StatusCode = http.StatusBadRequest
	rerr.Cause = cause
	return rerr
}

func ParseJWT[T any](secretFunc jwt.Keyfunc, encodedToken string, claims *JWTClaims[T], options ...jwt.ParserOption) (*jwt.Token, error) {
	options = append([]jwt.ParserOption{jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired()}, options...)
	token, err := jwt.ParseWithClaims(encodedToken, claims, secretFunc, options...)
	if err != nil {
		rerr := NewAPIError("unauthorized")
		rerr.StatusCode = http.StatusUnauthorized
		if errors.Is(err, jwt.ErrTokenMalformed) {
			rerr.Msg = "malformed token"
			rerr.StatusCode = http.StatusBadRequest
		}
		rerr.Cause = err
		return nil, rerr
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	if _, ok := token.Claims.(*JWTClaims[T]); ok {
		// exp is required above; also refuse lifetimes beyond the configured cap (1m clock leeway)
		if exp, err := token.Claims.GetExpirationTime(); err != nil || exp == nil || time.Until(exp.Time) > config.TokenMaxLifetime+time.Minute {
			rerr := NewAPIError("unauthorized")
			rerr.StatusCode = http.StatusUnauthorized
			rerr.Cause = jwt.ErrTokenInvalidClaims
			return nil, rerr
		}
		return token, nil
	}

	return nil, errors.New("malformed token")
}
