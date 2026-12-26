//go:build windows

package util

import "golang.org/x/sys/windows"

func ReadDiskSpace(path string) (DiskSpace, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return DiskSpace{}, err
	}

	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(pathPtr, &free, &total, &totalFree); err != nil {
		return DiskSpace{}, err
	}

	return DiskSpace{Total: total, Free: free}, nil
}
