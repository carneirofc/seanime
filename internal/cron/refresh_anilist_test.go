package cron

import (
	"bytes"
	"errors"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"seanime/internal/core"
	"seanime/internal/local"
	"seanime/internal/util"
)

type failingLocalManager struct {
	local.Manager
}

func (failingLocalManager) SynchronizeLocal() error {
	return errors.New("collection not set")
}

func TestSynchronizeLocalLogsError(t *testing.T) {
	var logs bytes.Buffer
	logger := zerolog.New(&logs)

	synchronizeLocal(&JobCtx{App: &core.App{Logger: &logger, LocalManager: failingLocalManager{}}})

	require.Contains(t, logs.String(), "collection not set")
}

func TestJobsLogPanics(t *testing.T) {
	for name, job := range map[string]func(*JobCtx){
		"RefreshAnilistDataJob": RefreshAnilistDataJob,
		"SyncLocalDataJob":      SyncLocalDataJob,
	} {
		t.Run(name, func(t *testing.T) {
			before := len(util.GlobalLogBufferTail(1 << 20))
			require.NotPanics(t, func() { job(&JobCtx{}) }) // no App
			require.Contains(t, string(util.GlobalLogBufferTail(1 << 20)[before:]), name)
		})
	}
}
