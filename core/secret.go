package core

import (
	"errors"
	"sync"
	"sync/atomic"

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

// secret -> cipher.AEAD; AES-GCM holds no per-call state, so it is safe for
// concurrent Seal/Open.
var aeadBySecret sync.Map
var aeadBySecretCount atomic.Int32

// secrets are the vault secret and the configured user passwords; the cap
// bounds the memory held for deployments with many users. The cap is
// approximate: concurrent first-time stores can pass it by a few entries.
const aeadBySecretMaxCount = 64

func getAEAD(secret string) (cipher.AEAD, error) {
	if aead, ok := aeadBySecret.Load(secret); ok {
		return aead.(cipher.AEAD), nil
	}

	block, err := aes.NewCipher(derive32ByteKey(secret))
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	if aeadBySecretCount.Load() < aeadBySecretMaxCount {
		if _, loaded := aeadBySecret.LoadOrStore(secret, aead); !loaded {
			aeadBySecretCount.Add(1)
		}
	}
	return aead, nil
}

func Encrypt(secret, value string) (string, error) {
	aesGCM, err := getAEAD(secret)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	buf := make([]byte, nonceSize, nonceSize+len(value)+aesGCM.Overhead())
	nonce := buf[:nonceSize]
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// seal in place: the plaintext is placed right after the nonce
	plaintext := append(buf, value...)[nonceSize:]
	nonce_and_ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)

	return util.Base64EncodeByte(nonce_and_ciphertext), nil
}

func Decrypt(secret, value string) (string, error) {
	nonce_and_ciphertext, err := util.Base64DecodeToByte(value)
	if err != nil {
		return "", err
	}

	aesGCM, err := getAEAD(secret)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(nonce_and_ciphertext) < nonceSize {
		return "", errors.New("malformed ciphertext")
	}
	nonce, ciphertext := nonce_and_ciphertext[:nonceSize], nonce_and_ciphertext[nonceSize:]

	plaintext, err := aesGCM.Open(ciphertext[:0], nonce, ciphertext, nil)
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
