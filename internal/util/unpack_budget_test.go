package util

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"seanime/internal/testutil/rarfixture"

	"github.com/stretchr/testify/require"
)

func limitServerUnpacking(t testing.TB, limits UnpackLimits) {
	t.Helper()
	SetServerUnpackLimits(limits)
	t.Cleanup(func() { SetServerUnpackLimits(UnpackLimits{}) })
}

func requireEmptyDir(t testing.TB, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestUnpackBudgetSharesBytesBetweenEntries(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 10})

	first, err := io.ReadAll(budget.Reader(strings.NewReader("123456")))
	require.NoError(t, err)
	require.Equal(t, "123456", string(first))

	second, err := io.ReadAll(budget.Reader(strings.NewReader("7890")))
	require.NoError(t, err)
	require.Equal(t, "7890", string(second))

	empty, err := io.ReadAll(budget.Reader(strings.NewReader("")))
	require.NoError(t, err)
	require.Empty(t, empty)

	_, err = io.ReadAll(budget.Reader(strings.NewReader("x")))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
}

func TestUnpackBudgetNeverHandsOutMoreThanTheLimit(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 5})

	content, err := io.ReadAll(budget.Reader(strings.NewReader(strings.Repeat("x", 100))))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
	require.Len(t, content, 5)
}

func TestUnpackBudgetCountsFoldersInEntryPaths(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Entries: 3})
	require.NoError(t, budget.AddEntry("a.txt"))
	require.NoError(t, budget.AddEntry("folder/b.txt"))
	require.ErrorIs(t, budget.AddEntry("c.txt"), ErrArchiveTooLarge)

	for _, nested := range []string{"a/b/c/d", `a\b\c\d`, "a/b/c/d/"} {
		require.ErrorIs(t, NewUnpackBudget(UnpackLimits{Entries: 3}).AddEntry(nested), ErrArchiveTooLarge, nested)
	}
}

func TestUnpackBudgetDefaultsAllowALargeSeasonPack(t *testing.T) {
	const episodes, episodeBytes = 26, 8 << 30

	budget := NewServerUnpackBudget()
	require.Greater(t, budget.bytesLeft, int64(episodes*episodeBytes))
	require.Greater(t, budget.entriesLeft, 100_000)
}

func TestUnpackingAnArchiveStopsAtTheLimit(t *testing.T) {
	half := strings.Repeat("\x00", 40<<10)
	zipPath := writeZipArchive(t, map[string]string{"a.mkv": half, "folder/b.mkv": half})
	rarPath := filepath.Join(t.TempDir(), "archive.rar")
	require.NoError(t, os.WriteFile(rarPath, rarfixture.StoredWithUndeclaredSizes(
		rarfixture.File{Name: "a.mkv", Body: half},
		rarfixture.File{Name: "folder/b.mkv", Body: half},
	), 0o600))

	for name, unpack := range map[string]func(dest string) error{
		"zip": func(dest string) error { return UnzipFile(zipPath, dest) },
		"rar": func(dest string) error { return UnrarFile(rarPath, dest) },
	} {
		t.Run(name+" within the limits", func(t *testing.T) {
			limitServerUnpacking(t, UnpackLimits{Bytes: 80 << 10, Entries: 3})
			dest := filepath.Join(t.TempDir(), "dest")
			require.NoError(t, unpack(dest))
			content, err := os.ReadFile(filepath.Join(dest, "folder", "b.mkv"))
			require.NoError(t, err)
			require.Equal(t, half, string(content))
		})

		t.Run(name+" with too many bytes", func(t *testing.T) {
			limitServerUnpacking(t, UnpackLimits{Bytes: 80<<10 - 1})
			root := t.TempDir()
			require.ErrorIs(t, unpack(filepath.Join(root, "dest")), ErrArchiveTooLarge)
			requireEmptyDir(t, root)
		})

		t.Run(name+" with too many entries", func(t *testing.T) {
			limitServerUnpacking(t, UnpackLimits{Entries: 2})
			root := t.TempDir()
			require.ErrorIs(t, unpack(filepath.Join(root, "dest")), ErrArchiveTooLarge)
			requireEmptyDir(t, root)
		})
	}
}
