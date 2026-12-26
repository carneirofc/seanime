package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadAllLimited(t *testing.T) {
	content, err := ReadAllLimited(strings.NewReader("1234"), 4)
	require.NoError(t, err)
	require.Equal(t, "1234", string(content))

	_, err = ReadAllLimited(strings.NewReader("12345"), 4)
	require.ErrorIs(t, err, ErrTooLarge)
}
