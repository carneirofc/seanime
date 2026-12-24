package cron

import (
	"seanime/internal/events"
	"seanime/internal/util"
)

func RefreshAnilistDataJob(c *JobCtx) {
	defer util.RecoverInModule("cron/RefreshAnilistDataJob")

	if c.App.Settings == nil || c.App.Settings.Library == nil {
		return
	}

	// Throttled app-side, so most of these ten-minute ticks make no AniList request.
	_ = c.App.RefreshViewer(false)

	// Refresh the Anilist Collection
	animeCollection, _ := c.App.RefreshAnimeCollection()
	c.App.WSEventManager.SendEvent(events.RefreshedAnilistAnimeCollection, animeCollection)

	mangaCollection, _ := c.App.RefreshMangaCollection()
	c.App.WSEventManager.SendEvent(events.RefreshedAnilistMangaCollection, mangaCollection)
}

func SyncLocalDataJob(c *JobCtx) {
	defer util.RecoverInModule("cron/SyncLocalDataJob")

	if c.App.Settings == nil || c.App.Settings.Library == nil {
		return
	}

	// Only synchronize local data if the user is not simulated
	if c.App.Settings.Library.AutoSyncOfflineLocalData && !c.App.GetUser().IsSimulated {
		synchronizeLocal(c)
	}

	// Only synchronize local data if the user is not simulated
	if c.App.Settings.Library.AutoSaveCurrentMediaOffline && !c.App.GetUser().IsSimulated {
		added, err := c.App.LocalManager.AutoTrackCurrentMedia()
		if err != nil {
			c.App.Logger.Warn().Err(err).Msg("cron: Failed to save current media for offline use")
		}
		if added && c.App.Settings.Library.AutoSyncOfflineLocalData {
			go func() {
				defer util.RecoverInModule("cron/synchronizeLocal")
				synchronizeLocal(c)
			}()
		}
	}
}

func synchronizeLocal(c *JobCtx) {
	if err := c.App.LocalManager.SynchronizeLocal(); err != nil {
		c.App.Logger.Warn().Err(err).Msg("cron: Failed to synchronize local data")
	}
}
