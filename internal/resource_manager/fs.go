package resourcemanager

import (
	"io/fs"
	"path/filepath"
)

type FS interface {
	Stat(path string) (fs.FileInfo, error)
	Walk(path string, fn filepath.WalkFunc) error
}
