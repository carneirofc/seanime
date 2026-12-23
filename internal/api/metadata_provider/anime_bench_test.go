package metadata_provider

import (
	"seanime/internal/api/anilist"
	"seanime/internal/api/metadata"
	"strconv"
	"testing"

	"github.com/samber/mo"
)

// One pass over the episodes of a series, which is what opening an entry does.
func BenchmarkGetEpisodeMetadata(b *testing.B) {
	const episodes = 100

	anime := &metadata.AnimeMetadata{Episodes: make(map[string]*metadata.EpisodeMetadata)}
	for i := 1; i <= episodes; i++ {
		ep := strconv.Itoa(i)
		anime.Episodes[ep] = &metadata.EpisodeMetadata{Episode: ep, EpisodeNumber: i, Title: "Episode " + ep}
	}
	wrapper := &AnimeWrapperImpl{
		metadata:  mo.Some(anime),
		baseAnime: &anilist.BaseAnime{ID: 1, Title: &anilist.BaseAnime_Title{English: new("Sample")}},
	}

	b.ReportAllocs()
	for b.Loop() {
		for i := 1; i <= episodes; i++ {
			wrapper.GetEpisodeMetadata(strconv.Itoa(i))
		}
	}
}
