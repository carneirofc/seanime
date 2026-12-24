package fillermanager

import (
	"seanime/internal/api/filler"
	"seanime/internal/database/db"
	"seanime/internal/util"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeFillerAPI struct {
	episodes []string
}

func (f fakeFillerAPI) Search(filler.SearchOptions) (*filler.SearchResult, error) {
	return &filler.SearchResult{Slug: "slug"}, nil
}

func (f fakeFillerAPI) FindFillerData(string) (*filler.Data, error) {
	return &filler.Data{FillerEpisodes: f.episodes}, nil
}

// Run with -race: the refresh job used to edit the items other requests were reading, and dropped
// the cache between their check and their read.
func TestRefetchFillerDataWhileReading(t *testing.T) {
	database, err := db.NewDatabase(t.TempDir(), "filler_test", util.NewLogger())
	require.NoError(t, err)
	for id := 1; id <= 5; id++ {
		require.NoError(t, database.InsertMediaFiller("test", id, "slug", time.Now(), []string{"1"}))
	}

	fm := New(&NewFillerManagerOptions{DB: database, Logger: util.NewLogger()})
	fm.fillerApi = fakeFillerAPI{episodes: []string{"2"}}

	done := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					_, found := fm.GetFillerEpisodes(3)
					if !found {
						t.Error("filler data disappeared during a refresh")
						return
					}
				}
			}
		})
	}

	for range 10 {
		require.NoError(t, fm.RefetchFillerData())
	}
	close(done)
	wg.Wait()

	require.False(t, fm.IsEpisodeFiller(3, 1))
	require.True(t, fm.IsEpisodeFiller(3, 2))
}

type countingFillerAPI struct {
	fakeFillerAPI
	active, peak atomic.Int32
}

func (f *countingFillerAPI) FindFillerData(slug string) (*filler.Data, error) {
	active := f.active.Add(1)
	defer f.active.Add(-1)
	for peak := f.peak.Load(); active > peak && !f.peak.CompareAndSwap(peak, active); peak = f.peak.Load() {
	}
	time.Sleep(5 * time.Millisecond)
	return f.fakeFillerAPI.FindFillerData(slug)
}

func TestRefetchFillerDataLimitsConcurrency(t *testing.T) {
	database, err := db.NewDatabase(t.TempDir(), "filler_test", util.NewLogger())
	require.NoError(t, err)
	const count = 5 * maxConcurrentRefetches
	for id := 1; id <= count; id++ {
		require.NoError(t, database.InsertMediaFiller("test", id, "slug", time.Now(), []string{"1"}))
	}

	api := &countingFillerAPI{fakeFillerAPI: fakeFillerAPI{episodes: []string{"2"}}}
	fm := New(&NewFillerManagerOptions{DB: database, Logger: util.NewLogger()})
	fm.fillerApi = api

	require.NoError(t, fm.RefetchFillerData())
	require.EqualValues(t, maxConcurrentRefetches, api.peak.Load())
	for id := 1; id <= count; id++ {
		require.True(t, fm.IsEpisodeFiller(id, 2))
	}
}
