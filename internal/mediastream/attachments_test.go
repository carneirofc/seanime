package mediastream

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"seanime/internal/mediastream/cassette"
	"seanime/internal/mediastream/videofile"

	"github.com/labstack/echo/v4"
	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
)

func TestExtractedFilesStayInsideTheirCacheDir(t *testing.T) {
	repo, loadedHash, _ := newDirectPlayTestRepository(t)
	repo.cacheDir = t.TempDir()
	repo.transcoder = mo.Some(&cassette.Cassette{})

	subsDir := videofile.GetFileSubsCacheDir(repo.cacheDir, loadedHash)
	attDir := videofile.GetFileAttCacheDir(repo.cacheDir, loadedHash)
	require.NoError(t, os.MkdirAll(subsDir, 0o755))
	require.NoError(t, os.MkdirAll(attDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(subsDir, "0.ass"), []byte("subs"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(attDir, "My Font.ttf"), []byte("font"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(repo.cacheDir, "secret"), []byte("secret"), 0o600))

	serve := func(handler func(echo.Context) error, wildcard string) (*httptest.ResponseRecorder, error) {
		rec := httptest.NewRecorder()
		c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
		c.SetParamNames("*")
		c.SetParamValues(wildcard)
		return rec, handler(c)
	}

	rec, err := serve(repo.ServeEchoExtractedSubtitles, "0.ass")
	require.NoError(t, err)
	require.Equal(t, "subs", rec.Body.String())

	rec, err = serve(repo.ServeEchoExtractedAttachments, "My%20Font.ttf")
	require.NoError(t, err)
	require.Equal(t, "font", rec.Body.String())

	for name, handler := range map[string]func(echo.Context) error{
		"subs": repo.ServeEchoExtractedSubtitles,
		"att":  repo.ServeEchoExtractedAttachments,
	} {
		for _, wildcard := range []string{"../../../secret", "%2e%2e%2f%2e%2e%2f%2e%2e%2fsecret", ""} {
			rec, err := serve(handler, wildcard)
			require.Error(t, err, "%s %q", name, wildcard)
			require.NotContains(t, rec.Body.String(), "secret")
		}
	}
}
