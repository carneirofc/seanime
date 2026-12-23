package anilist

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"reflect"

	"github.com/gqlgo/gqlgenc/clientv2"
)

// omitNilVariables drops nil entries from the GraphQL variables of an outgoing request.
//
// The generated client puts every argument in a fixed variables map, so an argument the caller left
// out is sent as an explicit null. In GraphQL that is not the same as omitting it: AniList applies
// the filter with a null value, answering 500 for `$status: null` and 400 for
// `$averageScore_greater: null`, and a null also overrides a default declared by the query.
//
// clientv2 encodes the body before it runs any interceptor, so the body is encoded again here.
func omitNilVariables(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
	if gqlInfo == nil || gqlInfo.Request == nil {
		return next(ctx, req, gqlInfo, res)
	}

	vars := maps.Clone(gqlInfo.Request.Variables)
	maps.DeleteFunc(vars, func(_ string, value any) bool { return isNilVariable(value) })
	if len(vars) == len(gqlInfo.Request.Variables) {
		return next(ctx, req, gqlInfo, res)
	}
	gqlInfo.Request.Variables = vars

	body, err := clientv2.MarshalJSON(ctx, gqlInfo.Request)
	if err != nil {
		return fmt.Errorf("anilist: failed to encode request: %w", err)
	}
	setRequestBody(req, body)

	return next(ctx, req, gqlInfo, res)
}

// setRequestBody replaces the body of req and keeps it replayable for the rate limit retries.
func setRequestBody(req *http.Request, body []byte) {
	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
}

// isNilVariable reports whether value encodes to null, including a typed nil such as (*int)(nil).
func isNilVariable(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}
