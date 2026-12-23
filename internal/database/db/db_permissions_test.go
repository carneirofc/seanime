package db

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreatePrivateFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not enforced on Windows")
	}
	dir := t.TempDir()

	created := filepath.Join(dir, "new.db")
	require.NoError(t, createPrivateFile(created))
	info, err := os.Stat(created)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	// An operator may share an existing database with a group on purpose
	existing := filepath.Join(dir, "existing.db")
	require.NoError(t, os.WriteFile(existing, []byte("data"), 0o640))
	require.NoError(t, createPrivateFile(existing))
	info, err = os.Stat(existing)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	content, err := os.ReadFile(existing)
	require.NoError(t, err)
	require.Equal(t, "data", string(content))
}
