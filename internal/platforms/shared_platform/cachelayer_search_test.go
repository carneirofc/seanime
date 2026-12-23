package shared_platform

import (
	"context"
	"testing"

	"seanime/internal/api/anilist"

	"github.com/stretchr/testify/require"
)

func TestSearchCacheKeyDependsOnValuesNotAddresses(t *testing.T) {
	c := &CacheLayer{}
	key := func(genres, tags []*string, sort anilist.MediaSort, format *anilist.MediaFormat) string {
		return c.generateCacheKey(new(1), genres, tags, []*anilist.MediaSort{new(sort)}, format)
	}

	base := key(nil, nil, anilist.MediaSortSearchMatch, new(anilist.MediaFormatTv))
	require.Equal(t, base, key(nil, nil, anilist.MediaSortSearchMatch, new(anilist.MediaFormatTv)))
	require.NotEqual(t, base, key(nil, nil, anilist.MediaSortScoreDesc, new(anilist.MediaFormatTv)))
	require.NotEqual(t, base, key(nil, nil, anilist.MediaSortSearchMatch, new(anilist.MediaFormatMovie)))
	require.NotEqual(t, base, key(nil, nil, anilist.MediaSortSearchMatch, nil))

	genre := []*string{new("Mecha")}
	require.NotEqual(t,
		key(genre, nil, anilist.MediaSortSearchMatch, nil),
		key(nil, genre, anilist.MediaSortSearchMatch, nil),
		"a genre and a tag of the same name are different searches")
}

func TestSearchFallsBackToCachedResult(t *testing.T) {
	client := &searchTestClient{res: &anilist.ListAnime{Page: &anilist.ListAnime_Page{Media: []*anilist.BaseAnime{{ID: 7}}}}}
	cacheLayer := newSearchTestCacheLayer(t, client)
	search := func(tag string) (*anilist.ListAnime, error) {
		return cacheLayer.ListAnime(context.Background(), new(1), nil, nil,
			[]*anilist.MediaSort{new(anilist.MediaSortScoreDesc)}, []*anilist.MediaStatus{new(anilist.MediaStatusFinished)},
			nil, []*string{&tag}, nil, new(anilist.MediaSeasonFall), nil, new(anilist.MediaFormatTv), nil)
	}

	_, err := search("Isekai")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		count, err := cacheLayer.fileCacher.CountPerm(cacheLayer.buckets[ListAnimeBucket])
		return err == nil && count == 1
	}, testTimeout, testTick)

	client.err = anilistErrorWithStatus(500, "Internal Server Error")
	res, err := search("Isekai")
	require.NoError(t, err)
	require.Equal(t, 7, res.Page.Media[0].ID)

	_, err = search("Robots")
	require.ErrorIs(t, err, errNoCachedData, "another tag must not be served the cached result")
}

func TestSearchCacheIsBounded(t *testing.T) {
	cacheLayer := newSearchTestCacheLayer(t, &searchTestClient{})
	bucket := cacheLayer.buckets[ListAnimeBucket]
	for i := range maxNonCollectionCacheEntries + 5 {
		require.NoError(t, cacheLayer.setBounded(bucket, cacheLayer.generateCacheKey(&i), i))
	}
	count, err := cacheLayer.fileCacher.CountPerm(bucket)
	require.NoError(t, err)
	require.Equal(t, maxNonCollectionCacheEntries, count)
}
