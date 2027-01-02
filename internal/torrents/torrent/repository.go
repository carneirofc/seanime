package torrent

import (
	"seanime/internal/api/metadata_provider"
	"seanime/internal/extension"
	hibiketorrent "seanime/internal/extension/hibike/torrent"
	"seanime/internal/util"
	"seanime/internal/util/result"
	"slices"
	"sync"

	"github.com/rs/zerolog"
)

type (
	Repository struct {
		logger                    *zerolog.Logger
		extensionBankRef          *util.Ref[*extension.UnifiedBank]
		animeProviderSearchCaches *result.Map[string, *result.Cache[string, *SearchData]]
		settings                  RepositorySettings
		metadataProviderRef       *util.Ref[metadata_provider.Provider]
		mu                        sync.Mutex
	}

	RepositorySettings struct {
		DefaultAnimeProvider string // Default torrent provider
		AutoSelectProvider   string
	}
)

type NewRepositoryOptions struct {
	Logger              *zerolog.Logger
	MetadataProviderRef *util.Ref[metadata_provider.Provider]
	ExtensionBankRef    *util.Ref[*extension.UnifiedBank]
}

func NewRepository(opts *NewRepositoryOptions) *Repository {
	ret := &Repository{
		logger:                    opts.Logger,
		metadataProviderRef:       opts.MetadataProviderRef,
		extensionBankRef:          opts.ExtensionBankRef,
		animeProviderSearchCaches: result.NewMap[string, *result.Cache[string, *SearchData]](),
		settings:                  RepositorySettings{},
		mu:                        sync.Mutex{},
	}

	sub := ret.extensionBankRef.Get().Subscribe("torrent-repository")

	go func() {
		for {
			select {
			case <-sub.OnExtensionAdded():
				//r.logger.Debug().Msg("torrent repo: Anime provider extension added")
				ret.OnExtensionReloaded()
			case <-sub.OnExtensionRemoved():
				ret.OnExtensionReloaded()
			}
		}
	}()

	return ret
}
func (r *Repository) OnExtensionReloaded() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reloadExtensions()
}

// This is called each time a new extension is added or removed
func (r *Repository) reloadExtensions() {
	// Searches create the cache of a provider when they need it. The map itself is never replaced,
	// because searches read it without holding the lock.
	r.animeProviderSearchCaches.Clear()

	// Check if the default provider is in the list of providers
	//if r.settings.DefaultAnimeProvider != "" && r.settings.DefaultAnimeProvider != "none" {
	//	if _, ok := r.extensionBankRef.Get().Get(r.settings.DefaultAnimeProvider); !ok {
	//		//r.logger.Error().Str("defaultProvider", r.settings.DefaultAnimeProvider).Msg("torrent repo: Default torrent provider not found in extensions")
	//		// Set the default provider to empty
	//		r.settings.DefaultAnimeProvider = ""
	//	}
	//}

	//r.logger.Trace().Str("defaultProvider", r.settings.DefaultAnimeProvider).Msg("torrent repo: Reloaded extensions")
}

// SetSettings should be called after the repository is created and settings are refreshed
func (r *Repository) SetSettings(s *RepositorySettings) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.logger.Trace().Msg("torrent repo: Setting settings")

	if s != nil {
		r.settings = *s
	} else {
		r.settings = RepositorySettings{
			DefaultAnimeProvider: "",
		}
	}

	if r.settings.DefaultAnimeProvider == "none" {
		r.settings.DefaultAnimeProvider = ""
	}

	// Reload extensions after settings change
	r.reloadExtensions()
}

func (r *Repository) GetDefaultAnimeProviderExtension() (extension.AnimeTorrentProviderExtension, bool) {
	return r.GetAnimeProviderExtensionOrFirst(r.getSettings().DefaultAnimeProvider)
}

func (r *Repository) getSettings() RepositorySettings {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.settings
}

func (r *Repository) GetSelectedAnimeProviderExtension() (extension.AnimeTorrentProviderExtension, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.settings.DefaultAnimeProvider == "" {
		return nil, false
	}
	return r.GetAnimeProviderExtension(r.settings.DefaultAnimeProvider)
}

// DEPRECATED: Use GetDefaultAnimeProviderExtension instead
func (r *Repository) GetAutoSelectProviderExtension() (extension.AnimeTorrentProviderExtension, bool) {
	settings := r.getSettings()
	if settings.AutoSelectProvider == "" {
		return r.GetDefaultAnimeProviderExtension()
	}
	return r.GetAnimeProviderExtensionOrFirst(settings.AutoSelectProvider)
}

func (r *Repository) GetAnimeProviderExtension(id string) (extension.AnimeTorrentProviderExtension, bool) {
	return extension.GetExtension[extension.AnimeTorrentProviderExtension](r.extensionBankRef.Get(), id)
}

// GetAnimeProviderExtensionOrFirst returns the extension with the given ID. If it is not loaded, it returns the
// default one, or the first main provider. The stored choice is kept, since the extension may come back.
func (r *Repository) GetAnimeProviderExtensionOrFirst(id string) (extension.AnimeTorrentProviderExtension, bool) {
	if ext, found := r.GetAnimeProviderExtension(id); found {
		return ext, true
	}
	ext, found := r.GetAnimeProviderExtension(r.getSettings().DefaultAnimeProvider)
	if !found {
		ext, found = r.getFirstAnimeProviderExtension()
	}
	if id != "" {
		event := r.logger.Warn().Str("provider", id)
		if found {
			event = event.Str("replacement", ext.GetID())
		}
		event.Msg("torrent repo: The selected provider is not installed or not loaded, choose another one in the settings")
	}
	return ext, found
}

// getFirstAnimeProviderExtension returns the first main provider by ID, so that the same one replaces a missing
// provider every time. Special providers cannot be the default and are the last resort.
func (r *Repository) getFirstAnimeProviderExtension() (extension.AnimeTorrentProviderExtension, bool) {
	var first extension.AnimeTorrentProviderExtension
	for _, id := range r.GetAllAnimeProviderExtensionIds() {
		ext, found := r.GetAnimeProviderExtension(id)
		if !found {
			continue
		}
		if ext.GetProvider().GetSettings().Type == hibiketorrent.AnimeProviderTypeMain {
			return ext, true
		}
		if first == nil {
			first = ext
		}
	}
	return first, first != nil
}

// GetAnimeProviderExtensionOrDefault returns the extension with the given ID, or the default one
func (r *Repository) GetAnimeProviderExtensionOrDefault(id string) (extension.AnimeTorrentProviderExtension, bool) {
	ext, found := extension.GetExtension[extension.AnimeTorrentProviderExtension](r.extensionBankRef.Get(), id)
	if !found {
		return r.GetDefaultAnimeProviderExtension()
	}
	return ext, true
}

// GetAllAnimeProviderExtensionIds returns the sorted IDs of the loaded providers
func (r *Repository) GetAllAnimeProviderExtensionIds() []string {
	ids := make([]string, 0)
	extension.RangeExtensions[extension.AnimeTorrentProviderExtension](r.extensionBankRef.Get(), func(id string, ext extension.AnimeTorrentProviderExtension) bool {
		ids = append(ids, id)
		return true
	})
	slices.Sort(ids)
	return ids
}

func (r *Repository) GetAnimeProviderExtensionsBy(pred func(ext extension.AnimeTorrentProviderExtension) bool) []extension.AnimeTorrentProviderExtension {
	exts := make([]extension.AnimeTorrentProviderExtension, 0)
	extension.RangeExtensions[extension.AnimeTorrentProviderExtension](r.extensionBankRef.Get(), func(id string, ext extension.AnimeTorrentProviderExtension) bool {
		if pred(ext) {
			exts = append(exts, ext)
		}
		return true
	})
	return exts
}
