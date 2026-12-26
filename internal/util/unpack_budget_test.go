package util

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"seanime/internal/testutil/rarfixture"

	"github.com/stretchr/testify/require"
)

func limitServerUnpacking(t testing.TB, limits UnpackLimits) {
	t.Helper()
	SetServerUnpackLimits(limits)
	t.Cleanup(func() { SetServerUnpackLimits(UnpackLimits{}) })
}

func requireEmptyDir(t testing.TB, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestUnpackBudgetSharesBytesBetweenEntries(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 10, EntryBytes: 10})

	first, err := io.ReadAll(budget.Reader(strings.NewReader("123456")))
	require.NoError(t, err)
	require.Equal(t, "123456", string(first))

	second, err := io.ReadAll(budget.Reader(strings.NewReader("7890")))
	require.NoError(t, err)
	require.Equal(t, "7890", string(second))

	empty, err := io.ReadAll(budget.Reader(strings.NewReader("")))
	require.NoError(t, err)
	require.Empty(t, empty)

	_, err = io.ReadAll(budget.Reader(strings.NewReader("x")))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
}

func TestUnpackBudgetNeverHandsOutMoreThanTheLimit(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 5, EntryBytes: 5})

	content, err := io.ReadAll(budget.Reader(strings.NewReader(strings.Repeat("x", 100))))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
	require.Len(t, content, 5)
}

func TestUnpackBudgetCountsFoldersInEntryPaths(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Entries: 3})
	require.NoError(t, budget.AddEntry("a.txt"))
	require.NoError(t, budget.AddEntry("folder/b.txt"))
	require.ErrorIs(t, budget.AddEntry("c.txt"), ErrArchiveTooLarge)

	for _, nested := range []string{"a/b/c/d", `a\b\c\d`, "a/b/c/d/"} {
		require.ErrorIs(t, NewUnpackBudget(UnpackLimits{Entries: 3}).AddEntry(nested), ErrArchiveTooLarge, nested)
	}
}

func TestUnpackBudgetDefaultsAllowALargeSeasonPack(t *testing.T) {
	const episodes, episodeBytes = 26, 8 << 30

	budget := NewServerUnpackBudget(t.TempDir())
	require.Greater(t, budget.bytesLeft, int64(episodes*episodeBytes))
	require.Greater(t, budget.entriesLeft, 100_000)
}

func TestUnpackBudgetLimitsEachEntry(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 100, EntryBytes: 10})

	for range 3 {
		content, err := io.ReadAll(budget.Reader(strings.NewReader("0123456789")))
		require.NoError(t, err)
		require.Len(t, content, 10)
	}

	content, err := io.ReadAll(budget.Reader(strings.NewReader("0123456789x")))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
	require.Len(t, content, 10)
}

func TestUnpackBudgetKeepsOneEntryToHalfTheTotalByDefault(t *testing.T) {
	budget := NewUnpackBudget(UnpackLimits{Bytes: 100})
	_, err := io.Copy(io.Discard, budget.Reader(strings.NewReader(strings.Repeat("x", 50))))
	require.NoError(t, err)

	budget = NewUnpackBudget(UnpackLimits{Bytes: 100})
	_, err = io.Copy(io.Discard, budget.Reader(strings.NewReader(strings.Repeat("x", 51))))
	require.ErrorIs(t, err, ErrArchiveTooLarge)
}

func TestDefaultsScaledDownUnpackASeasonPackAndAFilm(t *testing.T) {
	const gib = 1 << 10
	limitServerUnpacking(t, UnpackLimits{
		Bytes:        defaultMaxUnpackedBytes >> 20,
		EntryBytes:   defaultMaxUnpackedBytes / 2 >> 20,
		ReserveBytes: DiskReserveOff,
	})

	season := make(map[string]string)
	for episode := range 26 {
		season[fmt.Sprintf("Season 1/Episode %02d.mkv", episode+1)] = strings.Repeat("e", 8*gib)
	}
	largestDisc := map[string]string{"Film 2160p.mkv": strings.Repeat("f", 100*gib)}

	for name, entries := range map[string]map[string]string{"season": season, "film": largestDisc} {
		t.Run(name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "dest")
			require.NoError(t, UnzipFile(writeZipArchive(t, entries), dest))
			for entry, body := range entries {
				info, err := os.Stat(filepath.Join(dest, entry))
				require.NoError(t, err)
				require.Equal(t, int64(len(body)), info.Size())
			}
		})
	}
}

type fakeDisk struct {
	free       int64
	unreported int64
	reportsAll bool
	onRead     func()
	err        error
	reads      int
}

func (d *fakeDisk) use(t *testing.T) {
	t.Helper()
	previous := readDiskSpace
	readDiskSpace = func(string) (DiskSpace, error) {
		d.reads++
		if d.onRead != nil {
			d.onRead()
		}
		return DiskSpace{Total: 1 << 40, Free: uint64(max(0, d.free))}, d.err
	}
	t.Cleanup(func() { readDiskSpace = previous })
}

func (d *fakeDisk) Write(p []byte) (int, error) {
	if d.reportsAll {
		d.free -= int64(len(p))
	} else {
		d.unreported += int64(len(p))
	}
	return len(p), nil
}

func (d *fakeDisk) reallyFree() int64 {
	return d.free - d.unreported
}

func newBudgetOnDisk(t *testing.T, disk *fakeDisk, reserve int64) *UnpackBudget {
	t.Helper()
	disk.use(t)
	limitServerUnpacking(t, UnpackLimits{ReserveBytes: reserve})
	return NewServerUnpackBudget("destination")
}

func TestUnpackingLeavesTheDiskReserveFree(t *testing.T) {
	const mib = int64(1 << 20)

	for name, reportsAll := range map[string]bool{
		"disk that reports writes at once": true,
		"disk that reports writes later":   false,
	} {
		t.Run(name, func(t *testing.T) {
			disk := &fakeDisk{free: 50 * mib, reportsAll: reportsAll}
			budget := newBudgetOnDisk(t, disk, 20*mib)

			written, err := io.Copy(disk, budget.Reader(io.LimitReader(zeros{}, 100*mib)))
			require.ErrorIs(t, err, ErrDiskReserve)
			require.GreaterOrEqual(t, disk.reallyFree(), 20*mib)
			require.Greater(t, written, 29*mib, "the space above the reserve must be usable")
		})

		t.Run(name+" with enough space", func(t *testing.T) {
			disk := &fakeDisk{free: 50 * mib, reportsAll: reportsAll}
			budget := newBudgetOnDisk(t, disk, 20*mib)

			written, err := io.Copy(disk, budget.Reader(io.LimitReader(zeros{}, 30*mib)))
			require.NoError(t, err)
			require.Equal(t, 30*mib, written)
		})
	}
}

func TestUnpackingStopsWhenSomethingElseFillsTheDisk(t *testing.T) {
	const mib = int64(1 << 20)

	disk := &fakeDisk{free: 1000 * mib, reportsAll: true}
	disk.onRead = func() {
		if disk.reads == 3 {
			disk.free = 20 * mib
		}
	}
	budget := newBudgetOnDisk(t, disk, 20*mib)

	written, err := io.Copy(disk, budget.Reader(io.LimitReader(zeros{}, 100*mib)))
	require.ErrorIs(t, err, ErrDiskReserve)
	require.LessOrEqual(t, written, 2*diskCheckInterval)
}

func TestUnpackingCountsTheBlocksOfEmptyEntries(t *testing.T) {
	disk := &fakeDisk{free: 100 * diskBlockBytes}
	budget := newBudgetOnDisk(t, disk, 40*diskBlockBytes)

	for range 20 {
		require.NoError(t, budget.AddEntry("a/b/empty"))
	}
	require.ErrorIs(t, budget.AddEntry("a/b/empty"), ErrDiskReserve)
}

func TestUnpackingIsRefusedWhenTheFreeSpaceIsUnknown(t *testing.T) {
	t.Run("reading fails", func(t *testing.T) {
		budget := newBudgetOnDisk(t, &fakeDisk{err: os.ErrPermission}, 1)
		err := budget.AddEntry("a.mkv")
		require.ErrorIs(t, err, ErrDiskSpaceUnknown)
		require.ErrorIs(t, err, os.ErrPermission)
	})

	t.Run("volume reports no size", func(t *testing.T) {
		budget := newBudgetOnDisk(t, &fakeDisk{}, 1)
		readDiskSpace = func(string) (DiskSpace, error) { return DiskSpace{}, nil }
		require.ErrorIs(t, budget.AddEntry("a.mkv"), ErrDiskSpaceUnknown)
	})

	t.Run("reserve is switched off", func(t *testing.T) {
		disk := &fakeDisk{err: os.ErrPermission}
		require.NoError(t, newBudgetOnDisk(t, disk, DiskReserveOff).AddEntry("a.mkv"))
		require.Zero(t, disk.reads)
	})
}

func TestDiskReserveCoversPlainWrites(t *testing.T) {
	const mib = int64(1 << 20)
	disk := &fakeDisk{free: 50 * mib}
	disk.use(t)

	limitServerUnpacking(t, UnpackLimits{ReserveBytes: 20 * mib})
	written, err := io.Copy(NewServerDiskReserve("destination").Writer(disk), io.LimitReader(zeros{}, 100*mib))
	require.ErrorIs(t, err, ErrDiskReserve)
	require.GreaterOrEqual(t, disk.reallyFree(), 20*mib)
	require.Greater(t, written, 29*mib)

	limitServerUnpacking(t, UnpackLimits{ReserveBytes: DiskReserveOff})
	written, err = io.Copy(NewServerDiskReserve("destination").Writer(disk), io.LimitReader(zeros{}, 100*mib))
	require.NoError(t, err)
	require.Equal(t, 100*mib, written)
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestUnpackingAnArchiveStopsAtTheLimit(t *testing.T) {
	half := strings.Repeat("\x00", 40<<10)
	zipPath := writeZipArchive(t, map[string]string{"a.mkv": half, "folder/b.mkv": half})
	rarPath := filepath.Join(t.TempDir(), "archive.rar")
	require.NoError(t, os.WriteFile(rarPath, rarfixture.StoredWithUndeclaredSizes(
		rarfixture.File{Name: "a.mkv", Body: half},
		rarfixture.File{Name: "folder/b.mkv", Body: half},
	), 0o600))

	for name, unpack := range map[string]func(dest string) error{
		"zip": func(dest string) error { return UnzipFile(zipPath, dest) },
		"rar": func(dest string) error { return UnrarFile(rarPath, dest) },
	} {
		t.Run(name+" within the limits", func(t *testing.T) {
			limitServerUnpacking(t, UnpackLimits{Bytes: 80 << 10, Entries: 3, ReserveBytes: DiskReserveOff})
			dest := filepath.Join(t.TempDir(), "dest")
			require.NoError(t, unpack(dest))
			content, err := os.ReadFile(filepath.Join(dest, "folder", "b.mkv"))
			require.NoError(t, err)
			require.Equal(t, half, string(content))
		})

		t.Run(name+" with too many bytes", func(t *testing.T) {
			limitServerUnpacking(t, UnpackLimits{Bytes: 80<<10 - 1, EntryBytes: 40 << 10, ReserveBytes: DiskReserveOff})
			root := t.TempDir()
			require.ErrorIs(t, unpack(filepath.Join(root, "dest")), ErrArchiveTooLarge)
			requireEmptyDir(t, root)
		})

		for reason, refusal := range map[string]struct {
			limits UnpackLimits
			err    error
		}{
			"too many entries":    {UnpackLimits{Entries: 2, ReserveBytes: DiskReserveOff}, ErrArchiveTooLarge},
			"one entry too large": {UnpackLimits{EntryBytes: 40<<10 - 1, ReserveBytes: DiskReserveOff}, ErrArchiveTooLarge},
			"a disk too full":     {UnpackLimits{ReserveBytes: 1 << 62}, ErrDiskReserve},
		} {
			t.Run(name+" with "+reason, func(t *testing.T) {
				limitServerUnpacking(t, refusal.limits)
				root := t.TempDir()
				require.ErrorIs(t, unpack(filepath.Join(root, "dest")), refusal.err)
				requireEmptyDir(t, root)
			})
		}
	}
}
