package resourcemanager

type Metadata struct {
	ID   int
	Size int64
}

type AggregateMetadata struct {
	Files  []Metadata
	Folder []Metadata
}
