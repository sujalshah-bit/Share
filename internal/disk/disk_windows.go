//go:build windows

package disk

import "golang.org/x/sys/windows"

type windowsDisk struct{}

func NewDisk() Disk {
	return windowsDisk{}
}

func (d windowsDisk) Stat(path string) (DiskStats, error) {
	var free, total, avail uint64

	err := windows.GetDiskFreeSpaceEx(
		windows.StringToUTF16Ptr(path),
		&avail,
		&total,
		&free,
	)
	if err != nil {
		return DiskStats{}, err
	}

	return DiskStats{
		Total: total,
		Free:  avail,
	}, nil
}
