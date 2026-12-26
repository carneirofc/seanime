package pgs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestObjectSizeIsLimited(t *testing.T) {
	object := func(sequence byte, width, height uint16) []byte {
		return []byte{0, 1, 0, sequence, 0, 0, 4, byte(width >> 8), byte(width), byte(height >> 8), byte(height), 1}
	}

	for name, sequence := range map[string]byte{"single segment": 0xC0, "first segment": 0x80} {
		t.Run(name, func(t *testing.T) {
			decoder := NewPgsDecoder()
			_, err := decoder.parseODS(object(sequence, 65535, 65535))
			require.ErrorContains(t, err, "too large")
			require.Nil(t, decoder.currentObject)

			_, err = decoder.parseODS(object(sequence, 1920, 1080))
			require.NoError(t, err)
		})
	}
}
