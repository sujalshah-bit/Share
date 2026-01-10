package protocol

import "encoding/json"

type Envelope struct {
	Version int             `json:"version"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type ResourceClaimRequest struct {
	IDs []int `json:"ids"`
}

type ResourceAcceptance struct {
	FileIDs   []int `json:"file_ids"`
	FolderIDs []int `json:"folder_ids"`
}
