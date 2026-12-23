package filecache

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newTestCacher(t *testing.T) (*Cacher, string) {
	t.Helper()
	dir := t.TempDir()
	cacher, err := NewCacher(dir)
	require.NoError(t, err)
	return cacher, dir
}

func TestReadsDoNotWriteTheFile(t *testing.T) {
	cacher, dir := newTestCacher(t)
	bucket := NewPermanentBucket("bucket")
	require.NoError(t, cacher.SetPerm(bucket, "key", 1))

	path := filepath.Join(dir, "bucket.cache")
	require.NoError(t, os.Remove(path))

	all, err := GetAll[int](cacher, NewBucket("bucket", 0))
	require.NoError(t, err)
	require.Equal(t, map[string]int{"key": 1}, all)
	require.NoError(t, cacher.Close())
	require.NoFileExists(t, path)
}

func TestExpiredEntriesAreRemovedFromTheFile(t *testing.T) {
	cacher, dir := newTestCacher(t)
	bucket := NewBucket("bucket", time.Millisecond)
	require.NoError(t, cacher.Set(bucket, "a", 1))
	require.NoError(t, cacher.Set(bucket, "b", 2))
	time.Sleep(5 * time.Millisecond)

	var out int
	found, err := cacher.Get(bucket, "a", &out)
	require.NoError(t, err)
	require.False(t, found)
	all, err := GetAll[int](cacher, bucket)
	require.NoError(t, err)
	require.Empty(t, all)

	content, err := os.ReadFile(filepath.Join(dir, "bucket.cache"))
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(content))
}

// A stored value is a snapshot. The AniList cache returns the object it just stored, and callers
// modify it, which used to change the cached entry and race with other readers.
func TestStoredValueIsASnapshot(t *testing.T) {
	cacher, _ := newTestCacher(t)
	bucket := NewPermanentBucket("bucket")
	value := map[string]int{"progress": 1}
	require.NoError(t, cacher.SetPerm(bucket, "key", value))
	value["progress"] = 2

	var out map[string]int
	found, err := cacher.GetPerm(bucket, "key", &out)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, map[string]int{"progress": 1}, out)
}

func TestReadsFilesWrittenByEarlierVersions(t *testing.T) {
	cacher, dir := newTestCacher(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bucket.cache"), []byte(`{
		"perm":{"value":{"id":9007199254740993},"updated_at":"2026-01-02T03:04:05Z"},
		"expired":{"value":1,"expiration":"2020-01-02T03:04:05Z"},
		"null":{"value":null},
		"broken":null
	}`), 0o600))

	bucket := NewPermanentBucket("bucket")
	require.NoError(t, cacher.SetPerm(bucket, `quoted "key"`, "x"))

	reopened, err := NewCacher(dir)
	require.NoError(t, err)

	// Large integers used to be rounded through float64 when an untouched entry was saved again.
	var perm struct{ ID int64 }
	found, err := reopened.GetPerm(bucket, "perm", &perm)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(9007199254740993), perm.ID)

	fresh, err := reopened.GetPermFresh(bucket, "perm", &perm, time.Since(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	require.NoError(t, err)
	require.True(t, fresh, "updated_at must survive the rewrite")

	var str string
	found, err = reopened.GetPerm(bucket, `quoted "key"`, &str)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "x", str)

	var null *int
	found, err = reopened.GetPerm(bucket, "null", &null)
	require.NoError(t, err)
	require.True(t, found)
	require.Nil(t, null)

	found, err = reopened.Get(NewBucket("bucket", 0), "expired", &null)
	require.NoError(t, err)
	require.False(t, found)
	count, err := reopened.CountPerm(bucket)
	require.NoError(t, err)
	require.Equal(t, 3, count)
}

func TestFailedWriteKeepsThePreviousFile(t *testing.T) {
	cacher, dir := newTestCacher(t)
	bucket := NewPermanentBucket("bucket")
	require.NoError(t, cacher.SetPerm(bucket, "key", "old"))

	require.Error(t, cacher.SetPerm(bucket, "bad", make(chan int)))
	require.NoError(t, cacher.Close())

	reopened, err := NewCacher(dir)
	require.NoError(t, err)
	var out string
	found, err := reopened.GetPerm(bucket, "key", &out)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "old", out)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1, "no temporary file may be left behind")
}

func TestConcurrentWritesAreAllPersisted(t *testing.T) {
	cacher, dir := newTestCacher(t)
	bucket := NewPermanentBucket("bucket")

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			key := fmt.Sprint(i)
			if err := cacher.SetPerm(bucket, key, i); err != nil {
				t.Error(err)
			}
			var out int
			if found, err := cacher.GetPerm(bucket, key, &out); err != nil || !found || out != i {
				t.Errorf("key %s: found=%v value=%d err=%v", key, found, out, err)
			}
			if _, err := GetAll[int](cacher, NewBucket("bucket", 0)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	reopened, err := NewCacher(dir)
	require.NoError(t, err)
	count, err := reopened.CountPerm(bucket)
	require.NoError(t, err)
	require.Equal(t, 50, count)
}
