package anilist

import (
	"io"
	"net/http"
	"testing"

	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/stretchr/testify/require"

	"seanime/internal/util"
)

func TestCustomQueryResponses(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		data    any
		message string // expected error text
	}{
		{name: "data", status: http.StatusOK, body: `{"data":{"id":1}}`, data: map[string]any{"id": 1.0}},
		{name: "null data", status: http.StatusOK, body: `{"data":null}`},
		{name: "missing data", status: http.StatusOK, body: `{}`, message: "failed to parse data"},
		{name: "not JSON", status: http.StatusOK, body: `<html>`, message: "failed to decode response"},
		{name: "graphql error", status: http.StatusOK, body: `{"errors":[{"message":"Too complex"}],"data":null}`, message: "Too complex"},
		{name: "malformed graphql error", status: http.StatusOK, body: `{"errors":["bad"]}`, message: "unknown error"},
		{name: "rejected", status: http.StatusBadRequest, body: `{"errors":[{"message":"Validation error","status":400}],"data":null}`, message: "Validation error"},
		{name: "outage page", status: http.StatusBadGateway, body: `<html>`, message: "unexpected status 502 Bad Gateway"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recordAniListRequests(t, func(w http.ResponseWriter, _ int) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})

			data, err := CustomQuery(map[string]any{"query": "query { x }"}, util.NewLogger(), "")

			var queryErr *CustomQueryError
			var response *clientv2.ErrorResponse
			if tt.status == http.StatusOK {
				require.NotErrorAs(t, err, &queryErr)
			} else {
				require.ErrorAs(t, err, &queryErr)
				require.Equal(t, tt.status, queryErr.StatusCode)
				require.ErrorAs(t, err, &response)
				require.Equal(t, tt.status, response.NetworkError.Code)
			}

			if tt.message != "" {
				require.ErrorContains(t, err, tt.message)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.data, data)
		})
	}
}
