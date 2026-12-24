package updater

import (
	"os"
	"path/filepath"
	"runtime"
	"seanime/internal/util"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckSelfUpdateSupported(t *testing.T) {
	t.Run("writable directory", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, checkSelfUpdateSupported(filepath.Join(dir, "seanime")))

		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Empty(t, entries, "the write probe must not be left behind")
	})

	t.Run("unknown executable path", func(t *testing.T) {
		require.ErrorIs(t, checkSelfUpdateSupported(""), ErrSelfUpdateUnsupported)
	})

	t.Run("missing directory", func(t *testing.T) {
		require.ErrorIs(t, checkSelfUpdateSupported(filepath.Join(t.TempDir(), "missing", "seanime")), ErrSelfUpdateUnsupported)
	})

	if runtime.GOOS != "linux" {
		return
	}

	t.Run("package manager", func(t *testing.T) {
		err := checkSelfUpdateSupported("/usr/bin/seanime")
		require.ErrorIs(t, err, ErrSelfUpdateUnsupported)
		assert.ErrorContains(t, err, "package manager")
	})

	t.Run("AppImage", func(t *testing.T) {
		appDir := t.TempDir()
		t.Setenv("APPIMAGE", "/home/user/seanime.AppImage")
		t.Setenv("APPDIR", appDir)

		err := checkSelfUpdateSupported(filepath.Join(appDir, "seanime"))
		require.ErrorIs(t, err, ErrSelfUpdateUnsupported)
		assert.ErrorContains(t, err, "/home/user/seanime.AppImage")

		// Started from another AppImage's terminal
		require.NoError(t, checkSelfUpdateSupported(filepath.Join(t.TempDir(), "seanime")))
	})
}

func TestIsInDir(t *testing.T) {
	assert.True(t, isInDir("/usr/bin/seanime", "/usr/bin"))
	assert.False(t, isInDir("/usr/local/bin/seanime", "/usr/bin"))
	assert.False(t, isInDir("/usr/binaries/seanime", "/usr/bin"))
	assert.False(t, isInDir("/usr/bin/seanime", ""))
}

func TestStartSelfUpdate(t *testing.T) {
	// The test binary runs from a writable build directory, so the update is supported.
	su := &SelfUpdater{logger: util.NewLogger(), breakLoopCh: make(chan struct{}), updater: &Updater{}}
	require.NoError(t, su.Supported())

	su.StartSelfUpdate("", "")
	su.StartSelfUpdate("", "") // a second request must not close the channel again

	select {
	case <-su.Started():
	default:
		t.Fatal("the app loop was not asked to stop")
	}
}

func TestRemoveReplacedFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"seanime", "seanime.old", "seanime.exe.old", "LICENSE.old", "notes.old"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "photos.old"), 0o700))

	removeReplacedFiles(dir)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.ElementsMatch(t, []string{"seanime", "notes.old", "photos.old"}, names)
}

func writeTestFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
}

func readTestFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	require.NoError(t, filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			files[filepath.ToSlash(rel)+"/"] = ""
			return nil
		}
		content, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = string(content)
		return err
	}))
	return files
}

func TestInstallRelease(t *testing.T) {
	su := &SelfUpdater{logger: util.NewLogger()}

	t.Run("replaces the release files only", func(t *testing.T) {
		exeDir, newDir := t.TempDir(), t.TempDir()
		writeTestFiles(t, exeDir, map[string]string{"seanime": "old", "LICENSE": "license", "notes": "mine"})
		writeTestFiles(t, newDir, map[string]string{"seanime": "new", "docs/README": "readme"})

		replaced, err := su.installRelease(newDir, exeDir, "seanime", 0)
		require.NoError(t, err)
		assert.Equal(t, []string{filepath.Join(exeDir, "seanime")}, replaced)
		assert.Equal(t, map[string]string{
			"seanime": "new", "seanime.old": "old", "LICENSE": "license", "notes": "mine",
			"docs/": "", "docs/README": "readme",
		}, readTestFiles(t, exeDir))
	})

	t.Run("restores a partly installed release", func(t *testing.T) {
		exeDir, newDir := t.TempDir(), t.TempDir()
		// "zlast" comes last and cannot be renamed: a directory with content is in the way.
		installed := map[string]string{"seanime": "old", "LICENSE": "old license", "zlast": "old", "zlast.old/keep": ""}
		writeTestFiles(t, exeDir, installed)
		writeTestFiles(t, newDir, map[string]string{
			"seanime": "new", "LICENSE": "new license", "docs/README": "readme", "zlast": "new",
		})
		before := readTestFiles(t, exeDir)

		_, err := su.installRelease(newDir, exeDir, "seanime", 0)
		require.Error(t, err)
		assert.Equal(t, before, readTestFiles(t, exeDir))
	})

	t.Run("restores a partly written executable", func(t *testing.T) {
		exeDir, newDir := t.TempDir(), t.TempDir()
		writeTestFiles(t, exeDir, map[string]string{"seanime": "old"})
		// Opening a directory works and reading it fails, after the destination was created.
		require.NoError(t, os.Mkdir(filepath.Join(newDir, "target"), 0o700))
		if err := os.Symlink("target", filepath.Join(newDir, "seanime")); err != nil {
			t.Skip("symlinks are not available")
		}

		_, err := su.installRelease(newDir, exeDir, "seanime", 0)
		require.Error(t, err)
		assert.Equal(t, map[string]string{"seanime": "old"}, readTestFiles(t, exeDir))
	})

	t.Run("changes nothing without a new executable", func(t *testing.T) {
		exeDir, newDir := t.TempDir(), t.TempDir()
		writeTestFiles(t, exeDir, map[string]string{"seanime": "old", "LICENSE": "old"})
		writeTestFiles(t, newDir, map[string]string{"LICENSE": "new"})

		_, err := su.installRelease(newDir, exeDir, "seanime", 0)
		require.ErrorIs(t, err, os.ErrNotExist)
		assert.Equal(t, map[string]string{"seanime": "old", "LICENSE": "old"}, readTestFiles(t, exeDir))
	})
}

func TestWithoutUpdateFlag(t *testing.T) {
	assert.Equal(t,
		[]string{"seanime", "--datadir", "/data", "--port=1", "update"},
		withoutUpdateFlag([]string{"seanime", "-update", "--update", "--update=true", "--datadir", "/data", "--port=1", "update"}))
}

func TestDownloadVerifiesDigest(t *testing.T) {
	for _, tt := range []struct {
		name   string
		digest func(actual string) string
		err    error
	}{
		{"matching", func(actual string) string { return "sha256:" + actual }, nil},
		{"not published", func(string) string { return "" }, nil},
		{"mismatch", func(string) string { return "sha256:" + util.HashSHA256Hex("other") }, ErrChecksumMismatch},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newUpdaterTestFixture(t)
			u := fixture.newUpdater("2.0.2", nil)
			release, err := u.GetLatestRelease("github")
			require.NoError(t, err)

			// Learn the real checksum from an unverified download.
			asset := &release.Assets[0]
			dest := t.TempDir()
			fp, err := u.downloadAsset(asset.BrowserDownloadUrl, dest)
			require.NoError(t, err)
			content, err := os.ReadFile(fp)
			require.NoError(t, err)
			require.NoError(t, os.Remove(fp))

			asset.Digest = tt.digest(util.HashSHA256Hex(string(content)))
			_, err = u.downloadAsset(asset.BrowserDownloadUrl, dest)
			if tt.err == nil {
				require.NoError(t, err)
				assert.FileExists(t, fp)
				return
			}
			require.ErrorIs(t, err, tt.err)
			assert.NoFileExists(t, fp)
		})
	}
}
