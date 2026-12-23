package shared_platform

import (
	"context"
	"net/http"
	"testing"
	"time"

	"seanime/internal/api/anilist"
	"seanime/internal/events"

	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const (
	testTimeout = 5 * time.Second
	testTick    = time.Millisecond
)

// searchTestClient answers the search queries with a fixed error or result.
type searchTestClient struct {
	*cacheLayerTestClient
	err error
	res *anilist.ListAnime
}

func (c *searchTestClient) ListAnime(context.Context, *int, *string, *int, []*anilist.MediaSort, []*anilist.MediaStatus, []*string, []*string, *int, *anilist.MediaSeason, *int, *anilist.MediaFormat, *bool, ...clientv2.RequestInterceptor) (*anilist.ListAnime, error) {
	return c.res, c.err
}

func (c *searchTestClient) CustomQuery([]byte, *zerolog.Logger, ...string) (interface{}, error) {
	return nil, c.err
}

func newSearchTestCacheLayer(t *testing.T, client *searchTestClient) *CacheLayer {
	t.Helper()

	previousEventManager := events.GlobalWSEventManager
	events.GlobalWSEventManager = &events.GlobalWSEventManagerWrapper{}
	t.Cleanup(func() { events.GlobalWSEventManager = previousEventManager })

	client.cacheLayerTestClient = &cacheLayerTestClient{cacheDir: t.TempDir()}
	cacheLayer := newTestCacheLayer(t, client.cacheLayerTestClient)
	cacheLayer.anilistClientRef.Set(client)
	return cacheLayer
}

func searchAnime(c *CacheLayer) error {
	_, err := c.ListAnime(context.Background(), new(1), new("frieren"), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	return err
}

func TestCacheMissReportsUpstreamError(t *testing.T) {
	upstream := anilistErrorWithStatus(http.StatusInternalServerError, "Internal Server Error")
	cacheLayer := newSearchTestCacheLayer(t, &searchTestClient{err: upstream})

	_, customQueryErr := cacheLayer.CustomQuery([]byte(`{}`), cacheLayer.logger)
	for _, err := range []error{searchAnime(cacheLayer), customQueryErr} {
		require.ErrorIs(t, err, upstream)
		require.ErrorIs(t, err, errNoCachedData)
		require.ErrorContains(t, err, "no cached data", "the web client mutes errors by this text")
	}
}

func TestCacheMissReportsWhyCacheOnlyModeIsOn(t *testing.T) {
	upstream := anilistErrorWithStatus(http.StatusInternalServerError, "Internal Server Error")
	cacheLayer := newSearchTestCacheLayer(t, &searchTestClient{err: upstream})
	addFailureRecord(upstream)
	IsWorking.Store(false)

	err := searchAnime(cacheLayer)
	require.ErrorIs(t, err, upstream)
	require.ErrorIs(t, err, errNoCachedData)
	require.ErrorContains(t, err, "cache-only mode")

	// The background probe records its own failure; wait for it so it cannot leak into another test.
	require.Eventually(t, func() bool { return getRecentFailureCount() == 2 }, testTimeout, testTick)
}
