package scanner

import (
	"fmt"
	"seanime/internal/library/anime"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// BenchmarkMatcher matches a library of 200 series with 12 episodes each against 1000 entries.
func BenchmarkMatcher(b *testing.B) {
	const libraryDir = "/anime"

	first := []string{"Crimson", "Silent", "Eternal", "Hidden", "Broken", "Golden", "Frozen", "Lonely", "Distant", "Burning"}
	second := []string{"Garden", "Kingdom", "Orchestra", "Horizon", "Labyrinth", "Academy", "Voyage", "Alchemist", "Detective", "Summer"}
	third := []string{"of the Moon", "no Monogatari", "Chronicle", "Season 2", "Part 2", "The Final Season", "OVA", "Zero", "Reborn", "Sora"}

	media := make([]*anime.NormalizedMedia, 0, len(first)*len(second)*len(third))
	paths := make([]string, 0, 2400)
	for i, f := range first {
		for j, s := range second {
			for k, t := range third {
				id := i*100 + j*10 + k + 1
				title := fmt.Sprintf("%s %s %s", f, s, t)
				media = append(media, &anime.NormalizedMedia{
					ID: id,
					Title: &anime.NormalizedMediaTitle{
						Romaji:        new(title),
						English:       new("The " + title),
						UserPreferred: new(title),
					},
					Synonyms: []*string{new(f + s + " " + t)},
				})
				if id%5 == 0 {
					for ep := 1; ep <= 12; ep++ {
						paths = append(paths, fmt.Sprintf("%s/%s/[Group] %s - %02d (1080p) [ABCD1234].mkv", libraryDir, title, title, ep))
					}
				}
			}
		}
	}

	logger := zerolog.Nop()
	mc := NewMediaContainer(&MediaContainerOptions{AllMedia: media})
	parsed := make([]*anime.LocalFile, 0, len(paths))
	for _, path := range paths {
		parsed = append(parsed, anime.NewLocalFile(path, libraryDir))
	}

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		lfs := anime.CloneLocalFiles(parsed)
		b.StartTimer()

		matcher := &Matcher{LocalFiles: lfs, MediaContainer: mc, Logger: &logger}
		require.NoError(b, matcher.MatchLocalFilesWithMedia())
	}
}
