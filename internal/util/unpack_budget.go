package util

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
)

const (
	DiskReserveOff int64 = -1

	defaultMaxUnpackedBytes   int64 = 256 << 30
	defaultMaxUnpackedEntries       = 200_000
	defaultDiskReserveBytes   int64 = 2 << 30
)

var (
	ErrUnpackRefused   = errors.New("archive refused")
	ErrArchiveTooLarge = fmt.Errorf("%w: it unpacks to more than allowed", ErrUnpackRefused)
)

type UnpackLimits struct {
	Bytes        int64
	EntryBytes   int64
	Entries      int
	ReserveBytes int64
}

func (l UnpackLimits) WithDefaults() UnpackLimits {
	if l.Bytes == 0 {
		l.Bytes = defaultMaxUnpackedBytes
	}
	if l.EntryBytes == 0 {
		l.EntryBytes = l.Bytes / 2
	}
	if l.Entries == 0 {
		l.Entries = defaultMaxUnpackedEntries
	}
	if l.ReserveBytes == 0 {
		l.ReserveBytes = defaultDiskReserveBytes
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
	reserve     *diskReserve
}

func NewUnpackBudget(limits UnpackLimits) *UnpackBudget {
	limits = limits.WithDefaults()
	return &UnpackBudget{limits: limits, bytesLeft: limits.Bytes, entriesLeft: limits.Entries}
}

func NewServerUnpackBudget(destination string) *UnpackBudget {
	limits, _ := serverUnpackLimits.Load().(UnpackLimits)
	budget := NewUnpackBudget(limits)
	if budget.limits.ReserveBytes > 0 {
		budget.reserve = &diskReserve{dir: destination, bytes: budget.limits.ReserveBytes}
	}
	return budget
}

func (b *UnpackBudget) AddEntry(name string) error {
	pathElements := strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' })
	created := max(1, len(pathElements))
	b.entriesLeft -= created
	if b.entriesLeft < 0 {
		return fmt.Errorf("%w: more than %d files and folders", ErrArchiveTooLarge, b.limits.Entries)
	}
	return b.reserve.use(int64(created) * diskBlockBytes)
}

func (b *UnpackBudget) Reader(entry io.Reader) io.Reader {
	return &budgetReader{budget: b, entry: entry, entryLeft: b.limits.EntryBytes}
}

func (b *UnpackBudget) CopyAndClose(dst io.WriteCloser, entry io.Reader) error {
	return CopyAndClose(dst, b.Reader(entry))
}

type budgetReader struct {
	budget    *UnpackBudget
	entry     io.Reader
	entryLeft int64
}

func (r *budgetReader) Read(p []byte) (int, error) {
	n, err := r.entry.Read(p)
	if allowed := min(r.entryLeft, r.budget.bytesLeft); int64(n) > allowed {
		err = r.tooLarge()
		n = int(allowed)
	}
	if reserveErr := r.budget.reserve.use(int64(n)); reserveErr != nil {
		return 0, reserveErr
	}
	r.entryLeft -= int64(n)
	r.budget.bytesLeft -= int64(n)
	return n, err
}

func (r *budgetReader) tooLarge() error {
	if r.entryLeft < r.budget.bytesLeft {
		return fmt.Errorf("%w: one file holds more than %s", ErrArchiveTooLarge, Bytes(uint64(r.budget.limits.EntryBytes)))
	}
	return fmt.Errorf("%w: more than %s in total", ErrArchiveTooLarge, Bytes(uint64(r.budget.limits.Bytes)))
}
