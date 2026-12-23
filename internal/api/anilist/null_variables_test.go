package anilist

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testServerRequestProvider struct {
	capturingRequestProvider
	url string
}

func (p testServerRequestProvider) ApiUrl() string { return p.url }

// recordAniListRequests points the client at a local server and returns the variables of every
// request it receives. respond writes the reply for the nth request, starting at 0.
func recordAniListRequests(t *testing.T, respond func(w http.ResponseWriter, n int)) *[]map[string]any {
	t.Helper()

	requests := &[]map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || int64(len(body)) != r.ContentLength {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.Unmarshal(body, &payload); err != nil || payload.Query == "" {
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		*requests = append(*requests, payload.Variables)
		respond(w, len(*requests)-1)
	}))
	t.Cleanup(server.Close)

	prevProvider := CurrentRequestProvider()
	t.Cleanup(func() { require.NoError(t, SetRequestProvider(prevProvider)) })
	require.NoError(t, SetRequestProvider(testServerRequestProvider{
		capturingRequestProvider: capturingRequestProvider{client: server.Client()},
		url:                      server.URL,
	}))

	return requests
}

func respondEmptyPage(w http.ResponseWriter, _ int) {
	_, _ = io.WriteString(w, `{"data":{"Page":{"media":[]}}}`)
}

func TestSearchOmitsNilVariables(t *testing.T) {
	sort := []*MediaSort{new(MediaSortSearchMatch)}

	tests := []struct {
		name     string
		call     func(AnilistClient) error
		expected map[string]any
	}{
		{
			name: "anime",
			call: func(c AnilistClient) error {
				_, err := c.ListAnime(context.Background(), new(1), new("frieren"), new(10), sort, nil, nil, nil, nil, nil, nil, nil, new(false))
				return err
			},
			expected: map[string]any{"page": 1.0, "search": "frieren", "perPage": 10.0, "sort": []any{"SEARCH_MATCH"}, "isAdult": false},
		},
		{
			name: "manga",
			call: func(c AnilistClient) error {
				_, err := c.SearchBaseManga(context.Background(), new(1), new(10), sort, new("frieren"), nil)
				return err
			},
			expected: map[string]any{"page": 1.0, "search": "frieren", "perPage": 10.0, "sort": []any{"SEARCH_MATCH"}},
		},
		{
			name: "zero values and empty lists are kept",
			call: func(c AnilistClient) error {
				_, err := c.SearchBaseManga(context.Background(), new(0), nil, []*MediaSort{}, new(""), nil)
				return err
			},
			expected: map[string]any{"page": 0.0, "search": "", "sort": []any{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := recordAniListRequests(t, respondEmptyPage)
			require.NoError(t, tt.call(NewAnilistClient("", t.TempDir())))
			require.Equal(t, []map[string]any{tt.expected}, *requests)
		})
	}
}

// The retry path replays the body through GetBody, which must return the re-encoded one.
func TestOmitNilVariablesSurvivesRateLimitRetry(t *testing.T) {
	requests := recordAniListRequests(t, func(w http.ResponseWriter, n int) {
		if n == 0 {
			w.Header().Set("X-Ratelimit-Remaining", "0")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		respondEmptyPage(w, n)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := NewAnilistClient("", t.TempDir()).SearchBaseManga(ctx, new(1), nil, nil, new("frieren"), nil)
	require.NoError(t, err)

	want := map[string]any{"page": 1.0, "search": "frieren"}
	require.Equal(t, []map[string]any{want, want}, *requests)
}

func TestAniListClientHasATimeout(t *testing.T) {
	require.Equal(t, officialRequestTimeout, alHttpClient().Timeout, "a stalled connection would block a library scan forever")
}
