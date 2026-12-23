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
