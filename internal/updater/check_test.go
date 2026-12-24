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
		// Fork releases are vX.Y.Z-fork.N, see docs/DISTRIBUTION.md
		{
			currVersion:   "3.10.2-fork.2",
			latestVersion: "3.10.5-fork.1",
			shouldUpdate:  true,
		},
		{
			currVersion:   "3.10.5-fork.9",
			latestVersion: "3.10.5-fork.10",
			shouldUpdate:  true,
		},
		{
			currVersion:   "3.10.5-fork.10",
			latestVersion: "3.10.5-fork.9",
			shouldUpdate:  false,
		},
		{
			// The upstream release a fork build is based on is not an update
			currVersion:   "3.10.5-fork.1",
			latestVersion: "3.10.5",
			shouldUpdate:  false,
		},
		{
			// A "release candidate" identifier would outrank the release it precedes
			currVersion:   "3.10.5-fork.3-rc.1",
			latestVersion: "3.10.5-fork.3",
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
