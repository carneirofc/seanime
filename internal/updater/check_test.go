package updater

import (
	"seanime/internal/constants"
	"seanime/internal/events"
	"seanime/internal/util"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdater_getReleaseName(t *testing.T) {

	updater := Updater{}

	t.Log(updater.GetReleaseName(constants.Version))
}

func TestUpdater_FetchLatestRelease(t *testing.T) {
	fixture := newUpdaterTestFixture(t)

	updater := fixture.newUpdater(constants.Version, events.NewMockWSEventManager(util.NewLogger()))
	release, err := updater.fetchLatestRelease("github")
	require.NoError(t, err)
	require.NotNil(t, release)
	assert.Equal(t, fixture.release.TagName, release.TagName)
	assert.Len(t, release.Assets, len(fixture.release.Assets))
}

func TestUpdater_FetchLatestReleaseFromGitHub(t *testing.T) {
	fixture := newUpdaterTestFixture(t)

	updater := fixture.newUpdater(constants.Version, events.NewMockWSEventManager(util.NewLogger()))
	release, err := updater.fetchLatestReleaseFromGitHub()
	require.NoError(t, err)
	require.NotNil(t, release)
	assert.Equal(t, fixture.release.TagName, release.TagName)
	assert.Len(t, release.Assets, len(fixture.release.Assets))
}

func TestUpdater_CompareVersion(t *testing.T) {

	tests := []struct {
		currVersion   string
		latestVersion string
		shouldUpdate  bool
	}{
		{
			currVersion:   "0.2.2",
			latestVersion: "0.2.2",
			shouldUpdate:  false,
		},
		{
			currVersion:   "2.2.0-prerelease",
			latestVersion: "2.2.0",
			shouldUpdate:  true,
		},
		{
			currVersion:   "2.2.0",
			latestVersion: "2.2.0-prerelease",
			shouldUpdate:  false,
		},
		{
			currVersion:   "0.2.2",
			latestVersion: "0.2.3",
			shouldUpdate:  true,
		},
		{
			currVersion:   "0.2.2",
			latestVersion: "0.3.0",
			shouldUpdate:  true,
		},
		{
			currVersion:   "0.2.2",
			latestVersion: "1.0.0",
			shouldUpdate:  true,
		},
		{
			currVersion:   "0.2.2",
			latestVersion: "0.2.1",
			shouldUpdate:  false,
		},
		{
			currVersion:   "1.0.0",
			latestVersion: "0.2.1",
			shouldUpdate:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.currVersion+" to "+tt.latestVersion, func(t *testing.T) {
			updateType, shouldUpdate := util.CompareVersion(tt.currVersion, tt.latestVersion)
			assert.Equal(t, tt.shouldUpdate, shouldUpdate)
			t.Log(tt.latestVersion, updateType)
		})
	}

}

func TestUpdater(t *testing.T) {
	fixture := newUpdaterTestFixture(t)

	u := fixture.newUpdater("2.0.2", events.NewMockWSEventManager(util.NewLogger()))

	rl, err := u.GetLatestRelease("github")
	require.NoError(t, err)
	require.NotNil(t, rl)
	assert.Equal(t, fixture.release.TagName, rl.TagName)

	newV := strings.TrimPrefix(rl.TagName, "v")
	updateTypeI, shouldUpdate := util.CompareVersion(u.CurrentVersion, newV)
	isOlder := util.VersionIsOlderThan(u.CurrentVersion, newV)

	assert.True(t, isOlder)
	assert.True(t, shouldUpdate)
	assert.Equal(t, -3, updateTypeI)
}

func TestUpdater_ReleaseIsOffered(t *testing.T) {
	for _, tt := range []struct {
		installed, latest string
		offered           string // the type of the update, "" for none
	}{
		// The versions this fork used before 4.0.0
		{"3.8.7-fork.2", "4.0.0", MajorRelease},
		{"3.9.0-fork.1", "4.0.0", MajorRelease},
		{"3.9.1-fork.1", "4.0.0", MajorRelease},
		{"3.9.1-fork.2", "4.0.0", MajorRelease},
		{"3.9.1-fork.3", "4.0.0", MajorRelease},
		{"3.10.2-fork.2", "4.0.0", MajorRelease},
		{"4.0.0", "4.0.0", ""},
		{"4.0.0", "4.0.1", PatchRelease},
		{"4.0.0", "3.10.2-fork.2", ""},
		{"4.1.0-rc.1", "4.0.0", ""},
		{"4.1.0-rc.1", "4.1.0", PatchRelease},
		// GitHub never calls a pre-release the latest release; if one gets here it is not offered
		{"4.0.0", "4.1.0-rc.1", ""},
	} {
		t.Run(tt.installed+" to "+tt.latest, func(t *testing.T) {
			fixture := newUpdaterTestFixture(t)
			fixture.release.TagName = "v" + tt.latest
			fixture.release.Released = !strings.Contains(tt.latest, "-rc.")
			u := fixture.newUpdater(tt.installed, events.NewMockWSEventManager(util.NewLogger()))

			update, err := u.GetLatestUpdate()
			require.NoError(t, err)
			if tt.offered == "" {
				require.Nil(t, update)
				return
			}
			require.NotNil(t, update)
			assert.Equal(t, tt.offered, update.Type)
			assert.Equal(t, tt.installed, update.CurrentVersion)
			assert.Equal(t, tt.latest, update.Release.Version)
		})
	}
}

func TestUpdater_FetchLatestReleaseFromGitHubRejectsInsecureURL(t *testing.T) {
	oldFallbackGithubURL := githubReleaseUrl
	githubReleaseUrl = "http://example.com/releases/latest"
	t.Cleanup(func() {
		githubReleaseUrl = oldFallbackGithubURL
	})

	updater := New(constants.Version, util.NewLogger(), events.NewMockWSEventManager(util.NewLogger()))
	_, err := updater.fetchLatestReleaseFromGitHub()
	require.ErrorIs(t, err, ErrInsecureUpdateURL)
}

func TestUpdater_FetchLatestReleaseIgnoresLegacyChannels(t *testing.T) {
	fixture := newUpdaterTestFixture(t)

	updater := fixture.newUpdater(constants.Version, events.NewMockWSEventManager(util.NewLogger()))
	for _, channel := range []string{"github", "seanime", "seanime_nightly", ""} {
		release, err := updater.fetchLatestRelease(channel)
		require.NoError(t, err, channel)
		assert.Equal(t, fixture.release.TagName, release.TagName, channel)
	}
}

func TestUpdater_FetchLatestReleaseFromGitHubRejectsErrorStatus(t *testing.T) {
	fixture := newUpdaterTestFixture(t)
	githubReleaseUrl = fixture.deadAPIURL

	updater := fixture.newUpdater(constants.Version, events.NewMockWSEventManager(util.NewLogger()))
	_, err := updater.fetchLatestReleaseFromGitHub()
	require.Error(t, err)
}
