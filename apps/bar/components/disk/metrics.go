package disk

import (
	"fmt"
	"syscall"
)

// I/O functions injectable for testing.
var (
	readDiskUsageFn = readDiskUsageImpl
)

func readDiskUsage(mount string) (used, total uint64, err error) {
	return readDiskUsageFn(mount)
}

func readDiskUsageImpl(mount string) (used, total uint64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mount, &stat); err != nil {
		return 0, 0, fmt.Errorf("failed to get disk stats for %s: %w", mount, err)
	}
	if stat.Bsize <= 0 {
		return 0, 0, fmt.Errorf("invalid block size %d for %s", stat.Bsize, mount)
	}
	total = stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	used = total - free
	return used, total, nil
}
