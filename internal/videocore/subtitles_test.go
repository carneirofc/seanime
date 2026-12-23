package videocore

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"seanime/internal/mkvparser"
	"seanime/internal/security"

	"github.com/stretchr/testify/require"
)

func TestSubtitleFetchFollowsEgressPolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("1\n00:00:01,000 --> 00:00:02,000\nhello\n"))
	}))
	defer server.Close()
	vc := &VideoCore{}

	out, err := vc.FetchAndConvertSubsTo(server.URL+"/a.srt", mkvparser.SubtitleTypeWEBVTT)
	require.NoError(t, err)
	require.Contains(t, out, "hello")

	security.SetSecureMode(security.SecureModeHardened)
	t.Cleanup(func() { security.SetSecureMode("") })
	_, err = vc.FetchAndConvertSubsTo(server.URL+"/a.srt", mkvparser.SubtitleTypeWEBVTT)
	require.Error(t, err)
}

func TestFetchAndConvertSubsToReportsDownloadFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok.vtt" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("WEBVTT\n"))
	}))
	vc := &VideoCore{}

	content, err := vc.FetchAndConvertSubsTo(server.URL+"/ok.vtt", mkvparser.SubtitleTypeWEBVTT)
	require.NoError(t, err)
	require.Equal(t, "WEBVTT\n", content)

	_, err = vc.FetchAndConvertSubsTo(server.URL+"/missing.vtt", mkvparser.SubtitleTypeWEBVTT)
	require.ErrorContains(t, err, "404")

	// Nothing answers anymore: this used to return an empty file and no error
	server.Close()
	_, err = vc.FetchAndConvertSubsTo(server.URL+"/ok.vtt", mkvparser.SubtitleTypeWEBVTT)
	require.ErrorContains(t, err, "failed to fetch subtitle file")
}
