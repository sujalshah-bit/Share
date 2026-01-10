//go:build unix

package disk

import "golang.org/x/sys/unix"

type unixDisk struct{}

func NewDisk() Disk {
	return unixDisk{}
}

func (d unixDisk) Stat(path string) (DiskStats, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return DiskStats{}, err
	}

	return DiskStats{
		Total: st.Blocks * uint64(st.Bsize),
		Free:  st.Bavail * uint64(st.Bsize),
	}, nil
}
