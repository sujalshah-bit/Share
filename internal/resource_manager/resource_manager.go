package resourcemanager

import (
	"fmt"
	"io/fs"
)

type ResourceManager struct {
	fs      FS
	files   map[int]string
	folders map[int]string
}

func NewResourceManager(
	fs FS,
	files, folders map[int]string,
) *ResourceManager {
	return &ResourceManager{
		fs:      fs,
		files:   files,
		folders: folders,
	}
}
func (rm *ResourceManager) GenerateMetadata(ids []int) (AggregateMetadata, error) {
	var agg AggregateMetadata

	for _, id := range ids {

		// 🔹 FILE
		if path, ok := rm.files[id]; ok {
			info, err := rm.fs.Stat(path)
			if err != nil {
				return agg, err
			}

			agg.Files = append(agg.Files, Metadata{
				ID:   id,
				Size: info.Size(),
			})
			continue
		}

		// 🔹 FOLDER
		if path, ok := rm.folders[id]; ok {
			var size int64

			err := rm.fs.Walk(path, func(_ string, info fs.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					size += info.Size()
				}
				return nil
			})
			if err != nil {
				return agg, err
			}

			agg.Folder = append(agg.Folder, Metadata{
				ID:   id,
				Size: size,
			})
			continue
		}

		// 🔸 UNKNOWN ID
		return agg, fmt.Errorf("unknown resource id: %d", id)
	}

	return agg, nil
}
