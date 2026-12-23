package videocore

import (
	"net/http"
	"net/http/httptest"
	"seanime/internal/mkvparser"
	"testing"

	"github.com/stretchr/testify/require"
)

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
