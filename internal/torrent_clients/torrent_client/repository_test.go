package torrent_client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"seanime/internal/torrent_clients/transmission"
	"testing"

	"github.com/hekmon/transmissionrpc/v3"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestDeselectFilesReportsTransmissionFailures(t *testing.T) {
	const knownHash = "known"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Method    string `json:"method"`
			Tag       int    `json:"tag"`
			Arguments struct {
				IDs []any `json:"ids"`
			} `json:"arguments"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		res := map[string]any{"tag": body.Tag, "result": "success"}
		switch body.Method {
		case "torrent-get":
			torrents := make([]map[string]any, 0)
			if len(body.Arguments.IDs) == 1 && body.Arguments.IDs[0] == knownHash {
				torrents = append(torrents, map[string]any{"id": 7})
			}
			res["arguments"] = map[string]any{"torrents": torrents}
		case "torrent-set":
			res["result"] = "invalid argument"
		}
		_ = json.NewEncoder(w).Encode(res)
	}))
	defer server.Close()

	endpoint, err := url.Parse(server.URL)
	require.NoError(t, err)
	client, err := transmissionrpc.New(endpoint, nil)
	require.NoError(t, err)

	repo := &Repository{
		logger:       new(zerolog.Nop()),
		provider:     TransmissionClient,
		transmission: &transmission.Transmission{Client: client},
	}

	require.ErrorContains(t, repo.DeselectFiles("removed", []int{0}), "not found")
	require.ErrorContains(t, repo.DeselectFiles(knownHash, []int{0}), "invalid argument")
}
