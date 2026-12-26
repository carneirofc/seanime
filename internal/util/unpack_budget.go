package util

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
)

const (
	defaultMaxUnpackedBytes   int64 = 256 << 30
	defaultMaxUnpackedEntries       = 200_000
)

var ErrArchiveTooLarge = errors.New("archive unpacks to more than allowed")

type UnpackLimits struct {
	Bytes   int64
	Entries int
}

func (l UnpackLimits) withDefaults() UnpackLimits {
	if l.Bytes == 0 {
		l.Bytes = defaultMaxUnpackedBytes
	}
	if l.Entries == 0 {
		l.Entries = defaultMaxUnpackedEntries
	}
	return l
}

var serverUnpackLimits atomic.Value

func SetServerUnpackLimits(limits UnpackLimits) {
	serverUnpackLimits.Store(limits)
}

type UnpackBudget struct {
	limits      UnpackLimits
	bytesLeft   int64
	entriesLeft int
}

func NewUnpackBudget(limits UnpackLimits) *UnpackBudget {
	limits = limits.withDefaults()
	return &UnpackBudget{limits: limits, bytesLeft: limits.Bytes, entriesLeft: limits.Entries}
}

func NewServerUnpackBudget() *UnpackBudget {
	limits, _ := serverUnpackLimits.Load().(UnpackLimits)
	return NewUnpackBudget(limits)
}

func (b *UnpackBudget) AddEntry(name string) error {
	pathElements := strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' })
	b.entriesLeft -= max(1, len(pathElements))
	if b.entriesLeft < 0 {
		return fmt.Errorf("%w: more than %d files and folders", ErrArchiveTooLarge, b.limits.Entries)
	}
	return nil
}

func (b *UnpackBudget) Reader(src io.Reader) io.Reader {
	return &budgetReader{budget: b, src: src}
}

func (b *UnpackBudget) CopyAndClose(dst io.WriteCloser, src io.Reader) error {
	return CopyAndClose(dst, b.Reader(src))
}

type budgetReader struct {
	budget *UnpackBudget
	src    io.Reader
}

func (r *budgetReader) Read(p []byte) (int, error) {
	n, err := r.src.Read(p)
	if int64(n) > r.budget.bytesLeft {
		n = int(r.budget.bytesLeft)
		err = fmt.Errorf("%w: more than %s", ErrArchiveTooLarge, Bytes(uint64(r.budget.limits.Bytes)))
	}
	r.budget.bytesLeft -= int64(n)
	return n, err
}
