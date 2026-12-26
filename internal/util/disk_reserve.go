package util

import (
	"errors"
	"fmt"
	"math"
)

const (
	diskCheckInterval int64 = 4 << 20
	diskBlockBytes    int64 = 4 << 10
)

var (
	ErrDiskReserve      = fmt.Errorf("%w: not enough free disk space", ErrUnpackRefused)
	ErrDiskSpaceUnknown = fmt.Errorf("%w: the free disk space could not be read", ErrUnpackRefused)

	errVolumeWithoutSize = errors.New("the volume reports no size")
)

var readDiskSpace = ReadDiskSpace

type diskReserve struct {
	dir   string
	bytes int64

	checked      bool
	freeAtStart  int64
	used         int64
	clearedUntil int64
}

func (r *diskReserve) use(n int64) error {
	if r == nil {
		return nil
	}
	if r.used+n > r.clearedUntil {
		if err := r.clear(n); err != nil {
			return err
		}
	}
	r.used += n
	return nil
}

func (r *diskReserve) clear(n int64) error {
	free, err := r.freeNow()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDiskSpaceUnknown, err)
	}

	usable := free - r.bytes
	if usable < n {
		return fmt.Errorf("%w: %s must stay free", ErrDiskReserve, Bytes(uint64(r.bytes)))
	}
	r.clearedUntil = r.used + min(usable, max(n, diskCheckInterval))
	return nil
}

func (r *diskReserve) freeNow() (int64, error) {
	space, err := readDiskSpace(r.dir)
	if err != nil {
		return 0, err
	}
	if space.Total == 0 {
		return 0, errVolumeWithoutSize
	}

	reported := int64(min(space.Free, math.MaxInt64))
	if !r.checked {
		r.checked = true
		r.freeAtStart = reported
	}
	freeAfterOwnWrites := r.freeAtStart - r.used
	return min(reported, freeAfterOwnWrites), nil
}
