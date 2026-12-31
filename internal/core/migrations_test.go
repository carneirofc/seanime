package core

import (
	"os"
	"path/filepath"
	"seanime/internal/constants"
	"seanime/internal/util/filecache"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestUpdateToVersion4(t *testing.T) {
	builtAs := constants.Version
	constants.Version = "4.0.0"
	t.Cleanup(func() { constants.Version = builtAs })

	const mediaInfo, onlineStream, other = "mediastream_mediainfo_x.cache", "onlinestream_x.cache", "manga_x.cache"
	for previous, tt := range map[string]struct {
		tour string
		kept []string
	}{
		"3.9.1-fork.2":  {"3.10.0", []string{other}},
		"3.9.1":         {"3.10.0", []string{other}},
		"3.10.2-fork.2": {"", []string{mediaInfo, onlineStream, other}},
		"3.10.5":        {"", []string{mediaInfo, onlineStream, other}},
		"4.0.0-rc.1":    {"", []string{mediaInfo, onlineStream, other}},
		"4.0.0":         {"", []string{mediaInfo, onlineStream, other}},
	} {
		t.Run(previous, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range []string{mediaInfo, onlineStream, other} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600))
			}
			cacher, err := filecache.NewCacher(dir)
			require.NoError(t, err)
			logger := zerolog.Nop()
			app := &App{Logger: &logger, FileCacher: cacher, previousVersion: previous}

			app.runMigrations()

			require.Equal(t, tt.tour, app.ShowTour)
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			var kept []string
			for _, entry := range entries {
				kept = append(kept, entry.Name())
			}
			require.ElementsMatch(t, tt.kept, kept)
		})
	}
}

func TestTourForPicksTheNewest(t *testing.T) {
	Tours["4.1.0"] = []string{"< 4.1.0-0", ">= 4.1.0-0, < 5.0.0-0"}
	t.Cleanup(func() { delete(Tours, "4.1.0") })

	for range 20 { // map iteration order is random
		require.Equal(t, "4.1.0", tourFor(semver.MustParse("3.9.1-fork.2"), semver.MustParse("4.1.0")))
	}
	require.Equal(t, "4.1.0", tourFor(semver.MustParse("4.0.0"), semver.MustParse("4.1.0")))
	require.Empty(t, tourFor(semver.MustParse("4.1.0"), semver.MustParse("4.1.1")))
}
