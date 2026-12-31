package constants

import (
	"seanime/internal/util"
	"time"
)

// Build identity. Release builds overwrite both at link time with the pushed tag and the
// commit time (-ldflags -X, see packaging/release/build.sh); a plain go build keeps these.
// They are variables because -X cannot set a constant. The packaging scripts read the
// Version line from this file, so keep it first and in this shape. Change it with
// packaging/release/version.sh, which keeps CHANGELOG.md in step.
var (
	Version   = "4.0.0"
	BuildTime = "unknown"
)

const (
	// UpstreamVersion is the upstream release this fork is synced to. Extensions, plugins and
	// Nakama peers are written against upstream, so they get this one instead of Version.
	UpstreamVersion      = "3.10.5"
	VersionName          = "Saisei"
	GcTime               = time.Minute * 30
	ConfigFileName       = "config.toml"
	MalClientId          = "51cb4294feb400f3ddc66a30f9b9a00f"
	DiscordApplicationId = "1224777421941899285"
	AnilistApiUrl        = "https://graphql.anilist.co"
)

const (
	SeanimeRoomsApiUrl   = "https://seanime.app/api/rooms"
	SeanimeRoomsApiWsUrl = "wss://seanime.app/api/rooms"
	SeanimeRoomsVersion  = "1.0.0"
)

var DefaultExtensionMarketplaceURL = util.Decode("aHR0cHM6Ly9yYXcuZ2l0aHVidXNlcmNvbnRlbnQuY29tLzVyYWhpbS9zZWFuaW1lLWV4dGVuc2lvbnMvcmVmcy9oZWFkcy9tYWluL21hcmtldHBsYWNlLmpzb24=")

// AnnouncementURL is the announcements feed. It is empty because the fork has no
// feed of its own yet; upstream announcements do not apply to fork builds.
var AnnouncementURL = ""
var InternalMetadataURL = util.Decode("aHR0cHM6Ly9hbmltZS5jbGFwLmluZw==")
