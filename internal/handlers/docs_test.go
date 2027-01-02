package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	httputil "seanime/internal/util/http"
	"strings"
	"testing"

	"github.com/goccy/go-json"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

type docsTransport func(*http.Request) (*http.Response, error)

func (f docsTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The first answer after a start was an object keyed by filename, later ones a list.
func TestHandleGetDocsAlwaysReturnsList(t *testing.T) {
	previousTransport, previousDocs := httputil.APIClient.Transport, cachedDocs
	t.Cleanup(func() { httputil.APIClient.Transport, cachedDocs = previousTransport, previousDocs })

	cachedDocs = nil
	httputil.APIClient.Transport = docsTransport(func(*http.Request) (*http.Response, error) {
		body := `[{"name":"HandleGetStatus","filename":"status.go"},{"name":"HandleGetDocs","filename":"docs.go"}]`
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	for _, name := range []string{"downloaded", "cached"} {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/api/v1/internal/docs", nil), rec)
			require.NoError(t, (&Handler{}).HandleGetDocs(c))

			var res struct {
				Data []*ApiDocsGroup `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
			require.Len(t, res.Data, 2)
		})
	}
}
