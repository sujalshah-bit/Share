package filesystem

import (
	"io/fs"
	"os"
	"path/filepath"
)

type OSFS struct{}

func (OSFS) Stat(path string) (fs.FileInfo, error) {
	return os.Stat(path)
}

func (OSFS) Walk(root string, fn filepath.WalkFunc) error {
	return filepath.Walk(root, fn)
}
