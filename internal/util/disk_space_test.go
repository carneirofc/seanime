package util

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadDiskSpace(t *testing.T) {
	dir := t.TempDir()

	space, err := ReadDiskSpace(dir)
	require.NoError(t, err)
	require.Positive(t, space.Total)
	require.LessOrEqual(t, space.Free, space.Total)

	_, err = ReadDiskSpace(filepath.Join(dir, "missing"))
	require.Error(t, err)
}
