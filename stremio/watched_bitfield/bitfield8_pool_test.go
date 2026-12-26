package stremio_watched_bitfield

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Reused zlib writers and readers must not carry state between calls.
func TestBitField8ReusesCompressionState(t *testing.T) {
	inputs := [][]byte{
		{31, 0},
		bytes.Repeat([]byte{0xAA, 0x01, 0xFF}, 700),
		{},
		{1},
		bytes.Repeat([]byte{0x0F}, 5000),
	}
	for range 3 {
		for _, values := range inputs {
			var expected bytes.Buffer
			w, err := zlib.NewWriterLevel(&expected, 6)
			require.NoError(t, err)
			_, err = w.Write(values)
			require.NoError(t, err)
			require.NoError(t, w.Close())

			bf := NewBitField8WithValues(bytes.Clone(values), 0)
			text, err := bf.MarshalText()
			require.NoError(t, err)
			assert.Equal(t, base64.StdEncoding.EncodeToString(expected.Bytes()), string(text))

			var decoded BitField8
			require.NoError(t, decoded.UnmarshalText(text))
			assert.Equal(t, bf.values, decoded.values)

			var invalid BitField8
			err = invalid.UnmarshalText([]byte(base64.StdEncoding.EncodeToString([]byte("not zlib"))))
			assert.ErrorContains(t, err, "failed to create zlib reader")
			truncated := base64.StdEncoding.EncodeToString(expected.Bytes()[:len(expected.Bytes())-2])
			err = invalid.UnmarshalText([]byte(truncated))
			assert.ErrorContains(t, err, "failed to decompress data")
		}
	}
}
