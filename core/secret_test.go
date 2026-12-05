package core

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecrypt(t *testing.T) {
	t.Run("value encrypted before the cipher cache", func(t *testing.T) {
		value, err := Decrypt("test-secret", "1hzac4Gy8K+eR5MP5MC11DOet3c0P+Iz0ixBEzXmotPmDTeElxRVCP3vIcZBgJAysS8yi0NKokTWFs3dql4aeiSg")
		assert.NoError(t, err)
		assert.Equal(t, "https://example.com/file.mkv?token=abc", value)
	})

	t.Run("round trip", func(t *testing.T) {
		for _, value := range []string{"", "a", "https://example.com/file.mkv?token=abc"} {
			encrypted, err := Encrypt("test-secret", value)
			assert.NoError(t, err)
			decrypted, err := Decrypt("test-secret", encrypted)
			assert.NoError(t, err)
			assert.Equal(t, value, decrypted)
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		encrypted, err := Encrypt("test-secret", "value")
		assert.NoError(t, err)
		_, err = Decrypt("other-secret", encrypted)
		assert.Error(t, err)
	})
}

func TestEncryptDecryptConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			secret := fmt.Sprintf("secret-%d", i%4)
			value := fmt.Sprintf("value-%d", i)
			for range 100 {
				encrypted, err := Encrypt(secret, value)
				if !assert.NoError(t, err) {
					return
				}
				decrypted, err := Decrypt(secret, encrypted)
				if !assert.NoError(t, err) || !assert.Equal(t, value, decrypted) {
					return
				}
			}
		}()
	}
	wg.Wait()
}
