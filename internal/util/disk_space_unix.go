//go:build !windows

package util

import "golang.org/x/sys/unix"

func ReadDiskSpace(path string) (DiskSpace, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return DiskSpace{}, err
	}

	blockSize := uint64(stat.Bsize)
	return DiskSpace{Total: stat.Blocks * blockSize, Free: stat.Bavail * blockSize}, nil
}
