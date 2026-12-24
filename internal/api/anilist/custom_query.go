package anilist

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"seanime/internal/util"
	"time"

	"github.com/goccy/go-json"
	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/rs/zerolog"
)

func CustomQuery(body map[string]interface{}, logger *zerolog.Logger, token string) (data interface{}, err error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return customQuery(bodyBytes, logger, token)
}

func customQuery(body []byte, logger *zerolog.Logger, token ...string) (data interface{}, err error) {

	var rlRemainingStr string

	reqTime := time.Now()
	defer func() {
		timeSince := time.Since(reqTime)
		formattedDur := timeSince.Truncate(time.Millisecond).String()
		if err != nil {
			logger.Error().Str("duration", formattedDur).Str("rlr", rlRemainingStr).Err(err).Msg("anilist: Failed Request (custom query)")
		} else {
			if timeSince > 600*time.Millisecond {
				logger.Warn().Str("rtt", formattedDur).Str("rlr", rlRemainingStr).Msg("anilist: Long Request")
			} else {
				logger.Trace().Str("rtt", formattedDur).Str("rlr", rlRemainingStr).Msg("anilist: Successful Request")
			}
		}
	}()

	defer util.HandlePanicInModuleThen("api/anilist/custom_query", func() {
		err = errors.New("panic in customQuery")
	})

	var req *http.Request
	req, err = http.NewRequest("POST", alApiUrl(), bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	authToken := ""
	if len(token) > 0 {
		authToken = token[0]
	}

	if err = initAnilistReq(req.Context(), req, authToken); err != nil {
		return nil, err
	}

	var resp *http.Response
	resp, rlRemainingStr, err = doAniListRequestWithRetries(
		alHttpClient(),
		req,
		sharedAniListRateBlocker,
		sleepWithContext,
		func(waitSeconds int) {
			notifyAniListRateLimit(logger, waitSeconds)
		},
	)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.Header.Get("Content-Encoding") == "gzip" {
		resp.Body, err = gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("gzip decode failed: %w", err)
		}
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return parseCustomQueryResponse(respBody, resp.StatusCode)
}

// CustomQueryError is returned when AniList answers a custom query with an error status.
type CustomQueryError struct {
	StatusCode int
	Message    string // what AniList said about the error, or the status when it said nothing
}

func (e *CustomQueryError) Error() string {
	return e.Message
}

// Unwrap returns the error the generated client uses for the same reply, so that callers read the
// status of every AniList error in one way.
func (e *CustomQueryError) Unwrap() error {
	return &clientv2.ErrorResponse{NetworkError: &clientv2.HTTPError{Code: e.StatusCode, Message: e.Message}}
}

func parseCustomQueryResponse(body []byte, statusCode int) (interface{}, error) {
	var res map[string]interface{}
	decodeErr := json.Unmarshal(body, &res)

	message := ""
	if reqErrors, ok := res["errors"].([]interface{}); ok && len(reqErrors) > 0 {
		firstError, _ := reqErrors[0].(map[string]interface{})
		message, _ = firstError["message"].(string)
		message = cmp.Or(message, "anilist: unknown error")
	}

	if statusCode < 200 || statusCode > 299 {
		return nil, &CustomQueryError{
			StatusCode: statusCode,
			Message:    cmp.Or(message, fmt.Sprintf("anilist: unexpected status %d %s", statusCode, http.StatusText(statusCode))),
		}
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("failed to decode response: %w", decodeErr)
	}
	if message != "" {
		return nil, errors.New(message)
	}

	data, ok := res["data"]
	if !ok {
		return nil, errors.New("failed to parse data")
	}

	return data, nil
}
