package storageplanner

import (
	"github.com/sujalshah-bit/share/internal/disk"
	"github.com/sujalshah-bit/share/internal/protocol"
	resourcemanager "github.com/sujalshah-bit/share/internal/resource_manager"
)

type StoragePlanner struct {
	disk disk.DiskInfo
}

func NewStoragePlanner(disk disk.DiskInfo) *StoragePlanner {
	return &StoragePlanner{disk: disk}
}

func (p *StoragePlanner) Decide(
	dir string,
	meta resourcemanager.AggregateMetadata,
) (protocol.ResourceAcceptance, error) {

	free, err := p.disk.FreeBytes(dir)
	if err != nil {
		return protocol.ResourceAcceptance{}, err
	}

	var used int64
	var accepted protocol.ResourceAcceptance

	for _, f := range meta.Files {
		if used+f.Size > free {
			continue
		}
		used += f.Size
		accepted.FileIDs = append(accepted.FileIDs, f.ID)
	}

	for _, d := range meta.Folder {
		if used+d.Size > free {
			continue
		}
		used += d.Size
		accepted.FolderIDs = append(accepted.FolderIDs, d.ID)
	}

	return accepted, nil
}
