package shared_platform

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClosedCacheLayerSendsNoQueuedUpdates(t *testing.T) {
	client := &cacheLayerTestClient{cacheDir: t.TempDir()}
	cacheLayer := newTestCacheLayer(t, client)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cacheLayer.pendingUpdateSyncMutex.Lock()
	CloseClient(cacheLayer)
	update, err := cacheLayer.saveQueuedMediaListUpdate(queuedMediaListUpdate{MediaID: 101, Progress: new(3)})
	cacheLayer.pendingUpdateSyncMutex.Unlock()
	require.NoError(t, err)

	require.False(t, cacheLayer.syncOneQueuedUpdate(ctx, update))
	require.Empty(t, client.updateProgressCalls)
	require.Zero(t, getQueuedUpdate(t, cacheLayer, 101).Attempts, "closing must not count as a failed attempt")
}
