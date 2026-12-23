package filecache

import (
	"fmt"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

// benchMedia approximates a cached AniList media with its relations, about 25 KB of JSON.
type benchMedia struct {
	ID          int           `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Synonyms    []string      `json:"synonyms"`
	Relations   []*benchMedia `json:"relations,omitempty"`
}

func newBenchMedia(id int, relations int) *benchMedia {
	media := &benchMedia{
		ID:          id,
		Title:       fmt.Sprintf("Some reasonably long anime title %d", id),
		Description: fmt.Sprintf("%0800d", id),
		Synonyms:    []string{"synonym one", "synonym two", "synonym three"},
	}
	for i := range relations {
		media.Relations = append(media.Relations, newBenchMedia(id*1000+i, 0))
	}
	return media
}

func newBenchCacher(b *testing.B, entries int) (*Cacher, PermanentBucket) {
	b.Helper()
	dir := b.TempDir()
	bucket := NewPermanentBucket("bench")

	seed, err := NewCacher(dir)
	require.NoError(b, err)
	store, err := seed.getStore(bucket.Name())
	require.NoError(b, err)
	for i := range entries - 1 {
		value, err := json.Marshal(newBenchMedia(i, 25))
		require.NoError(b, err)
		store.data[fmt.Sprint(i)] = &cacheItem{Value: value}
	}
	require.NoError(b, seed.SetPerm(bucket, fmt.Sprint(entries-1), newBenchMedia(entries-1, 25)))

	// Reopen so the entries are the ones loaded from disk, as after a restart.
	cacher, err := NewCacher(dir)
	require.NoError(b, err)
	return cacher, bucket
}

// BenchmarkSetPerm writes one entry to a bucket of 500, as a library scan does per fetched media.
func BenchmarkSetPerm(b *testing.B) {
	cacher, bucket := newBenchCacher(b, 500)
	media := newBenchMedia(1, 25)
	b.ReportAllocs()
	for b.Loop() {
		require.NoError(b, cacher.SetPerm(bucket, "1", media))
	}
}

// BenchmarkSetPermParallel writes from many goroutines, as concurrent media tree fetches do.
func BenchmarkSetPermParallel(b *testing.B) {
	cacher, bucket := newBenchCacher(b, 500)
	media := newBenchMedia(1, 25)
	b.SetParallelism(4)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if err := cacher.SetPerm(bucket, "1", media); err != nil {
				b.Error(err)
			}
		}
	})
}

// BenchmarkGetPerm reads one entry, as every cache-first media lookup does.
func BenchmarkGetPerm(b *testing.B) {
	cacher, bucket := newBenchCacher(b, 500)
	b.ReportAllocs()
	for b.Loop() {
		var out benchMedia
		found, err := cacher.GetPerm(bucket, "1", &out)
		require.NoError(b, err)
		require.True(b, found)
	}
}

// BenchmarkGetAll reads a whole bucket, as the watch history does on every library load.
func BenchmarkGetAll(b *testing.B) {
	cacher, bucket := newBenchCacher(b, 100)
	b.ReportAllocs()
	for b.Loop() {
		all, err := GetAll[*benchMedia](cacher, NewBucket(bucket.Name(), 0))
		require.NoError(b, err)
		require.Len(b, all, 100)
	}
}
