package result

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBoundedCacheRefreshedValueOutlivesThePreviousExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := NewBoundedCache[string, int](1)

		cache.SetT("updated", 1, time.Minute)
		time.Sleep(30 * time.Second)
		cache.SetT("updated", 2, time.Minute)
		time.Sleep(40 * time.Second)
		value, ok := cache.Get("updated")
		require.True(t, ok)
		require.Equal(t, 2, value)

		// Evicted and set again, which left the timer of the first value behind.
		cache.SetT("evicted", 1, time.Minute)
		time.Sleep(30 * time.Second)
		cache.SetT("other", 1, time.Minute)
		cache.SetT("evicted", 2, time.Minute)
		time.Sleep(40 * time.Second)
		value, ok = cache.Get("evicted")
		require.True(t, ok)
		require.Equal(t, 2, value)

		time.Sleep(time.Minute)
		require.Zero(t, cache.Size(), "expired values are removed without being read")
	})
}

func TestBoundedCacheStartsNoGoroutinePerItem(t *testing.T) {
	cache := NewBoundedCache[int, int](10)
	before := runtime.NumGoroutine()
	for i := range 1000 {
		cache.Set(i, i)
	}
	require.Equal(t, 10, cache.Size())
	require.Less(t, runtime.NumGoroutine()-before, 100)
	cache.Clear()
}
