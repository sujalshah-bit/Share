package disk

import "syscall"

type DiskInfo interface {
	FreeBytes(dir string) (int64, error)
}

type OSdisk struct{}

func (OSdisk) FreeBytes(dir string) (int64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, err
	}
	return int64(stat.Bavail) * int64(stat.Bsize), nil
}
