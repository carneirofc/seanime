package util

import (
	"errors"
	"io"
)

var ErrTooLarge = errors.New("content is larger than the limit")

func ReadAllLimited(r io.Reader, limit int64) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > limit {
		return nil, ErrTooLarge
	}
	return content, nil
}
