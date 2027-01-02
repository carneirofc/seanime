package extension_repo

import (
	"os"
	"path/filepath"
	"seanime/internal/extension"
	hibiketorrent "seanime/internal/extension/hibike/torrent"
	"strings"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

const userConfigExtensionID = "configurable-provider"

// The magnet link returns what the placeholders were replaced with.
var userConfigPayload = strings.ReplaceAll(asyncAnimeTorrentProviderPayload, "magnet:?xt=urn:btih:async-search-hash", "{{host}}|{{password}}")

func testUserConfig() *extension.UserConfig {
	return &extension.UserConfig{
		Version: 1,
		Fields: []extension.ConfigField{
			{Type: extension.ConfigFieldTypeText, Name: "host", Label: "Host", Default: "default-host"},
			{Type: extension.ConfigFieldTypePassword, Name: "password", Label: "Password"},
		},
	}
}

func writeUserConfigExtensionSource(t *testing.T, srcDir string, version string, userConfig *extension.UserConfig, payload string) (manifestPath string) {
	t.Helper()

	require.NoError(t, os.WriteFile(filepath.Join(srcDir, "payload.js"), []byte(payload), 0600))
	raw, err := json.Marshal(extension.Extension{
		ID:          userConfigExtensionID,
		Name:        "Configurable Provider",
		Version:     version,
		PayloadURI:  "payload.js",
		Language:    extension.LanguageJavascript,
		Type:        extension.TypeAnimeTorrentProvider,
		Description: "Test provider",
		Author:      "Test",
		Lang:        "en",
		UserConfig:  userConfig,
	})
	require.NoError(t, err)
	manifestPath = filepath.Join(srcDir, "manifest.json")
	require.NoError(t, os.WriteFile(manifestPath, raw, 0600))
	return manifestPath
}

func TestCheckForUpdatesIgnoresUserConfig(t *testing.T) {
	requiredConfig := testUserConfig()
	requiredConfig.RequiresConfig = true

	tests := []struct {
		name       string
		userConfig *extension.UserConfig
		saved      map[string]string
		wantMagnet string
	}{
		{name: "no settings", wantMagnet: "{{host}}|{{password}}"},
		{name: "default settings", userConfig: testUserConfig(), wantMagnet: "default-host|"},
		{name: "saved settings", userConfig: testUserConfig(), saved: map[string]string{"host": "my-host", "password": "hunter2"}, wantMagnet: "my-host|hunter2"},
		{name: "partly saved settings", userConfig: testUserConfig(), saved: map[string]string{"password": "hunter2"}, wantMagnet: "default-host|hunter2"},
		{name: "required settings missing", userConfig: requiredConfig, wantMagnet: "{{host}}|{{password}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newExternalExtensionTestRepository(t)
			srcDir := t.TempDir()

			manifestPath := writeUserConfigExtensionSource(t, srcDir, "1.0.0", tt.userConfig, userConfigPayload)
			_, err := repo.InstallExternalExtension(manifestPath)
			require.NoError(t, err)
			if tt.saved != nil {
				require.NoError(t, repo.SaveExtensionUserConfig(userConfigExtensionID, &extension.SavedUserConfig{Version: 1, Values: tt.saved}))
			}

			// The running code has the settings.
			ext, found := repo.GetAnimeTorrentProviderExtensionByID(userConfigExtensionID)
			require.True(t, found)
			magnet, err := ext.GetProvider().GetTorrentMagnetLink(&hibiketorrent.AnimeTorrent{})
			require.NoError(t, err)
			require.Equal(t, tt.wantMagnet, magnet)

			require.Empty(t, repo.checkForUpdates())

			// The same version with other code.
			editedPayload := "// EDITED\n" + userConfigPayload
			writeUserConfigExtensionSource(t, srcDir, "1.0.0", tt.userConfig, editedPayload)
			updates := repo.checkForUpdates()
			require.Len(t, updates, 1)
			require.True(t, updates[0].PayloadChanged)

			// A new version with the same code.
			writeUserConfigExtensionSource(t, srcDir, "1.1.0", tt.userConfig, userConfigPayload)
			updates = repo.checkForUpdates()
			require.Len(t, updates, 1)
			require.Equal(t, "1.1.0", updates[0].Version)
			require.False(t, updates[0].PayloadChanged)
		})
	}
}

// The code editor shows this payload and saves it back to the extension's file.
func TestExtensionPayloadDoesNotContainUserConfig(t *testing.T) {
	saved := &extension.SavedUserConfig{Version: 1, Values: map[string]string{"host": "my-host", "password": "hunter2"}}

	t.Run("loaded", func(t *testing.T) {
		repo, _ := newExternalExtensionTestRepository(t)
		_, err := repo.InstallExternalExtension(writeUserConfigExtensionSource(t, t.TempDir(), "1.0.0", testUserConfig(), userConfigPayload))
		require.NoError(t, err)
		require.NoError(t, repo.SaveExtensionUserConfig(userConfigExtensionID, saved))

		require.Equal(t, userConfigPayload, repo.GetExtensionPayload(userConfigExtensionID))
	})

	t.Run("failed to load", func(t *testing.T) {
		repo, _ := newExternalExtensionTestRepository(t)
		payload := userConfigPayload + "\nthis is not code"
		_, err := repo.InstallExternalExtension(writeUserConfigExtensionSource(t, t.TempDir(), "1.0.0", testUserConfig(), payload))
		require.NoError(t, err)
		require.NoError(t, repo.SaveExtensionUserConfig(userConfigExtensionID, saved))

		invalid := repo.GetAllExtensions(false).InvalidExtensions
		require.Len(t, invalid, 1)
		require.Equal(t, payload, invalid[0].Extension.Payload)
		require.Equal(t, payload, repo.GetExtensionPayload(userConfigExtensionID))
	})
}

// Plugins are compiled separately from providers. In development mode the code comes from PayloadURI.
func TestDevelopmentPluginReceivesUserConfig(t *testing.T) {
	repo, extensionDir := newExternalExtensionTestRepository(t)
	payload := `function init() { if ("{{host}}" !== "my-host") throw new Error("got {{host}}") }`
	payloadPath := filepath.Join(t.TempDir(), "payload.js")
	require.NoError(t, os.WriteFile(payloadPath, []byte(payload), 0600))

	ext := testExternalExtension()
	ext.ID = "configurable-plugin"
	ext.Type = extension.TypePlugin
	ext.Plugin = &extension.PluginManifest{Version: extension.PluginManifestVersion}
	ext.Payload = ""
	ext.PayloadURI = payloadPath
	ext.IsDevelopment = true
	ext.UserConfig = testUserConfig()
	writeTestExternalExtension(t, extensionDir, ext)
	require.NoError(t, repo.SaveExtensionUserConfig(ext.ID, &extension.SavedUserConfig{Version: 1, Values: map[string]string{"host": "my-host"}}))

	require.Empty(t, repo.ListInvalidExtensions())
	_, found := repo.GetLoadedExtension(ext.ID)
	require.True(t, found)
	require.Equal(t, payload, repo.GetExtensionPayload(ext.ID))
}
