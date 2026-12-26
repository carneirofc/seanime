package debrid_client

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"seanime/internal/testutil"
	"seanime/internal/testutil/rarfixture"
	"seanime/internal/util"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeZipFixture(t testing.TB, entries map[string]string) string {
	t.Helper()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		writer, err := zw.Create(name)
		require.NoError(t, err)
		_, err = writer.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())

	archivePath := filepath.Join(t.TempDir(), "archive.zip")
	require.NoError(t, os.WriteFile(archivePath, buf.Bytes(), 0o644))
	return archivePath
}

func PrintPathStructure(path string, indent string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %w", path, err)
	}

	for _, entry := range entries {
		fmt.Println(indent + entry.Name())

		if entry.IsDir() {
			newIndent := indent + "  "
			newPath := filepath.Join(path, entry.Name())
			if err := PrintPathStructure(newPath, newIndent); err != nil {
				return err
			}
		} else {
		}
	}
	return nil
}

func writeFixtureFile(t testing.TB, root string, fixturePath string) string {
	t.Helper()

	target := filepath.Join(root, testutil.FixtureRelPath(fixturePath))
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(target, []byte("dummy content"), 0644); err != nil {
		t.Fatalf("failed to create file %s: %v", target, err)
	}

	return target
}

func failRename(t *testing.T) {
	t.Helper()

	old := renamePath
	renamePath = func(_, _ string) error { return errors.New("cross-device link") }
	t.Cleanup(func() { renamePath = old })
}

func TestCreateTempDir(t *testing.T) {

	files := []string{
		"/12345/Anime/Ep1.mkv",
		"/12345/Anime/Ep2.mkv",
	}

	root := t.TempDir()
	for _, file := range files {
		writeFixtureFile(t, root, file)
	}
	defer os.RemoveAll(root)

	err := PrintPathStructure(root, "")
	require.NoError(t, err)

}

func TestMoveContentsTo(t *testing.T) {
	tests := []struct {
		name      string
		files     []string
		dest      string
		expected  string
		expectErr bool
	}{
		{
			name: "Case 1: Move folder with files",
			files: []string{
				"/Anime/Ep1.mkv",
				"/Anime/Ep2.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/Anime",
			expectErr: false,
		},
		{
			name: "Case 2: Move folder with single hash directory",
			files: []string{
				"/12345/Anime/Ep1.mkv",
				"/12345/Anime/Ep2.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/Anime",
			expectErr: false,
		},
		{
			name: "Case 3: Move single file",
			files: []string{
				"/12345/Anime/Ep1.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/Ep1.mkv",
			expectErr: false,
		},
		{
			name:      "Case 5: Source directory does not exist",
			files:     []string{},
			dest:      "./dest",
			expected:  "",
			expectErr: true,
		},
		{
			name: "Case 6: Move single file with hash directory",
			files: []string{
				"/12345/Anime/Ep1.mkv",
			},
			dest:     "./dest",
			expected: "./dest/Ep1.mkv",
		},
		{
			name: "Case 7",
			files: []string{
				"Ep1.mkv",
			},
			dest:     "./dest",
			expected: "./dest/Ep1.mkv",
		},
		{
			name: "Case 8",
			files: []string{
				"Ep1.mkv",
				"Ep2.mkv",
			},
			dest:     "./dest",
			expected: "./dest/Ep2.mkv",
		},
		{
			name: "Case 9",
			files: []string{
				"/12345/Anime/Anime 1/Ep1.mkv",
				"/12345/Anime/Anime 1/Ep2.mkv",
				"/12345/Anime/Anime 2/Ep1.mkv",
				"/12345/Anime/Anime 2/Ep2.mkv",
				"/12345/Anime 2/Anime 3/Ep1.mkv",
				"/12345/Anime 2/Anime 3/Ep2.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/12345",
			expectErr: false,
		},
		{
			name: "Case 10",
			files: []string{
				"/Users/r/Downloads/b6aa416f662a2df83c6f5f79da95004ced59b8ef/Tsue to Tsurugi no Wistoria S01 1080p WEBRip DD+ x265-EMBER/[EMBER] Tsue to Tsurugi no Wistoria - 01.mkv",
				"/Users/r/Downloads/b6aa416f662a2df83c6f5f79da95004ced59b8ef/Tsue to Tsurugi no Wistoria S01 1080p WEBRip DD+ x265-EMBER/[EMBER] Tsue to Tsurugi no Wistoria - 02.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/Tsue to Tsurugi no Wistoria S01 1080p WEBRip DD+ x265-EMBER",
			expectErr: false,
		},
		{
			name: "Case 11",
			files: []string{
				"/Users/rahim/Downloads/80431b4f9a12f4e06616062d3d3973b9ef99b5e6/[SubsPlease] Bocchi the Rock! - 01 (1080p) [E04F4EFB]/[SubsPlease] Bocchi the Rock! - 01 (1080p) [E04F4EFB].mkv",
			},
			dest:      "./dest",
			expected:  "./dest/[SubsPlease] Bocchi the Rock! - 01 (1080p) [E04F4EFB].mkv",
			expectErr: false,
		},
		{
			name: "Case 12",
			files: []string{
				"/tmp/.tmp-123456/[EMBER] Tsue to Tsurugi no Wistoria - 01.mkv",
			},
			dest:      "./dest",
			expected:  "./dest/[EMBER] Tsue to Tsurugi no Wistoria - 01.mkv",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create the source directory structure
			root := t.TempDir()
			for _, file := range tt.files {
				writeFixtureFile(t, root, file)
			}

			PrintPathStructure(root, "")
			println("-----------------------------")

			// Create the destination directory
			dest := t.TempDir()

			// Move the contents
			err := moveContentsTo(root, dest)

			if (err != nil) != tt.expectErr {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectErr {
				expected := filepath.Join(dest, filepath.Base(tt.expected))
				if _, err := os.Stat(expected); os.IsNotExist(err) {
					t.Errorf("expected directory or file does not exist: %s", expected)
				}

				PrintPathStructure(dest, "")
			}
		})
	}
}

func TestMoveContentsToReturnsRenameError(t *testing.T) {
	failRename(t)

	root := t.TempDir()
	writeFixtureFile(t, root, "/Anime/Ep1.mkv")
	writeFixtureFile(t, root, "/Anime/Ep2.mkv")

	dest := t.TempDir()
	err := moveContentsTo(root, dest)

	require.Error(t, err)
	_, statErr := os.Stat(filepath.Join(dest, "Anime"))
	require.True(t, os.IsNotExist(statErr))
}

func TestMoveContentsToMobileCopiesWhenRenameFails(t *testing.T) {
	failRename(t)

	root := t.TempDir()
	writeFixtureFile(t, root, "/Anime/Ep1.mkv")
	writeFixtureFile(t, root, "/Anime/Ep2.mkv")

	dest := t.TempDir()
	err := moveContentsToMobile(root, dest)
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(dest, "Anime", "Ep1.mkv"))
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(dest, "Anime", "Ep2.mkv"))
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(root, "Anime"))
	require.True(t, os.IsNotExist(err))
}

func TestUnzipFileRejectsArchiveTraversal(t *testing.T) {
	archivePath := writeZipFixture(t, map[string]string{
		"../escape.txt": "pwned",
	})

	dest := t.TempDir()
	_, err := unzipFile(archivePath, dest)
	require.ErrorIs(t, err, util.ErrArchivePathTraversal)
	_, statErr := os.Stat(filepath.Join(dest, "escape.txt"))
	require.Error(t, statErr)
	require.True(t, os.IsNotExist(statErr))
}

func limitUnpacking(t *testing.T, limits util.UnpackLimits) {
	t.Helper()
	util.SetServerUnpackLimits(limits)
	t.Cleanup(func() { util.SetServerUnpackLimits(util.UnpackLimits{}) })
}

func TestExtractionStopsAtTheLimit(t *testing.T) {
	half := strings.Repeat("\x00", 40<<10)
	zipPath := writeZipFixture(t, map[string]string{"Ep1.mkv": half, "Extras/Ep2.mkv": half})
	rarPath := filepath.Join(t.TempDir(), "archive.rar")
	require.NoError(t, os.WriteFile(rarPath, rarfixture.StoredWithUndeclaredSizes(
		rarfixture.File{Name: "Ep1.mkv", Body: half},
		rarfixture.File{Name: "Extras/Ep2.mkv", Body: half},
	), 0o600))

	for name, extract := range map[string]func(dest string) (string, error){
		"zip": func(dest string) (string, error) { return unzipFile(zipPath, dest) },
		"rar": func(dest string) (string, error) { return unrarFile(rarPath, dest) },
	} {
		t.Run(name+" within the limits", func(t *testing.T) {
			limitUnpacking(t, util.UnpackLimits{Bytes: 80 << 10, Entries: 3, ReserveBytes: util.DiskReserveOff})
			extractedDir, err := extract(t.TempDir())
			require.NoError(t, err)
			content, err := os.ReadFile(filepath.Join(extractedDir, "Extras", "Ep2.mkv"))
			require.NoError(t, err)
			require.Equal(t, half, string(content))
		})

		for reason, refusal := range map[string]struct {
			limits util.UnpackLimits
			err    error
		}{
			"too many bytes":      {util.UnpackLimits{Bytes: 80<<10 - 1, EntryBytes: 40 << 10, ReserveBytes: util.DiskReserveOff}, util.ErrArchiveTooLarge},
			"too many entries":    {util.UnpackLimits{Entries: 2, ReserveBytes: util.DiskReserveOff}, util.ErrArchiveTooLarge},
			"one entry too large": {util.UnpackLimits{EntryBytes: 40<<10 - 1, ReserveBytes: util.DiskReserveOff}, util.ErrArchiveTooLarge},
			"a disk too full":     {util.UnpackLimits{ReserveBytes: 1 << 62}, util.ErrDiskReserve},
		} {
			t.Run(name+" with "+reason, func(t *testing.T) {
				limitUnpacking(t, refusal.limits)
				dest := t.TempDir()
				_, err := extract(dest)
				require.ErrorIs(t, err, refusal.err)
				left, err := os.ReadDir(dest)
				require.NoError(t, err)
				require.Empty(t, left)
			})
		}
	}
}
