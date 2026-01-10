package disk

type DiskInfo interface {
	FreeBytes(dir string) (int64, error)
}

type DiskStats struct {
	Total uint64
	Free  uint64
}

type Disk interface {
	Stat(path string) (DiskStats, error)
}
