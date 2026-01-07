package diff

import (
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/sujalshah-bit/share/internal/config"
)

const (
	pathFiles    = "config.sender.paths.files"
	pathFolder   = "config.sender.paths.folder"
	pathPeerAddr = "config.receiver.peer_addr"
)

func resource(id int, path string) config.Resource {
	return config.Resource{ID: id, Path: path}
}

func requestedResources(reqRequestedResources ...int) []int {
	return reqRequestedResources
}

func peerAddr(Addr string, SaveDir string, RequestedResources ...int) config.PeerAddr {
	return config.PeerAddr{Addr: Addr, RequestedResources: requestedResources(RequestedResources...), SaveDir: SaveDir}
}

func senderFiles(rs ...config.Resource) *config.Config {
	return config.NewConfigBuilder().WithFiles(rs...).Build()
}

func senderFolders(rs ...config.Resource) *config.Config {
	return config.NewConfigBuilder().WithFolders(rs...).Build()
}

func senderFilesAndFolders(f, fold []config.Resource) *config.Config {
	return config.NewConfigBuilder().WithFiles(f...).WithFolders(fold...).Build()
}

func receiverPeerAddr(rs ...config.PeerAddr) *config.Config {
	return config.NewConfigBuilder().WithPeerAddrs(rs...).Build()
}

func emptySender() *config.Config {
	return config.NewConfigBuilder().WithSender().Build()
}

func emptyReceiver() *config.Config {
	return config.NewConfigBuilder().WithReceiver().Build()
}
func ptr(v string) *string {
	return &v
}

// Test behaviour not implementation.
func TestDetectChanges(t *testing.T) {
	modifyFileInSenderChangedValue := "User/test.jpg"
	modifyFolderInSenderChangedValue := "User/tests/"

	tests := []struct {
		name string
		prev *config.Config
		curr *config.Config
		want []ChangeDetail
	}{
		{
			name: "Both Configs are nil",
			prev: nil,
			curr: nil,
			want: []ChangeDetail{},
		},
		{
			name: "Prev is nil and Curr's receiver is nil",
			prev: nil,
			curr: emptySender(),
			want: []ChangeDetail{},
		},
		{
			name: "Curr is nil and Prev's receiver is nil",
			prev: emptySender(),
			curr: nil,
			want: []ChangeDetail{},
		},
		{
			name: "Prev is nil and Curr's Sender is nil",
			prev: nil,
			curr: emptyReceiver(),
			want: []ChangeDetail{},
		},
		{
			name: "Prev was sender with files current has only empty receiver",
			prev: senderFiles(
				resource(2, "User/test.txt"),
			),
			curr: emptyReceiver(),
			want: []ChangeDetail{
				{
					Path: pathFiles,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(2, "User/test.txt")},
					},
					Type: Removed,
				},
			},
		},
		{
			name: "Prev was nil current has only empty receiver",
			prev: nil,
			curr: emptyReceiver(),
			want: []ChangeDetail{},
		},
		{
			name: "Curr is nil and Prev's Sender is nil",
			prev: emptyReceiver(),
			curr: nil,
			want: []ChangeDetail{},
		},
		{
			name: "modify file in sender",
			prev: senderFiles(
				resource(2, "User/test.txt"),
			),
			curr: senderFiles(
				resource(2, "User/test.jpg"),
			),
			want: []ChangeDetail{
				{
					Path: pathFiles,
					Value: Change[int]{
						ChangeKey:   config.FieldFilePath,
						PrimaryKey:  2,
						StringValue: ptr(modifyFileInSenderChangedValue),
					},
					Type: Modified,
				},
			},
		},
		{
			name: "modify Folder in sender and Add a folder",
			prev: senderFolders(
				resource(0, "User/test/"),
				resource(1, "User/test/"),
				resource(2, "User/test2/"),
			),
			curr: senderFolders(
				resource(0, "User/tests/"),
				resource(3, "User/test2/"),
				resource(2, "User/test2/"),
			),
			want: []ChangeDetail{
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(3, "User/test2/")},
					},
					Type: Added,
				},
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(1, "User/test/")},
					},
					Type: Removed,
				},
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:   config.FieldFolderPath,
						PrimaryKey:  0,
						StringValue: ptr(modifyFolderInSenderChangedValue),
					},
					Type: Modified,
				},
			},
		},
		{
			name: "remove folder in sender",
			prev: senderFolders(
				resource(1, "User/test/"),
			),
			curr: emptySender(),
			want: []ChangeDetail{
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(1, "User/test/")},
					},
					Type: Removed,
				},
			},
		},
		{
			name: "remove file and folder in sender",
			prev: senderFilesAndFolders(
				[]config.Resource{
					resource(2, "User/test.txt"),
				},
				[]config.Resource{
					resource(1, "User/test/"),
				},
			),
			curr: emptySender(),
			want: []ChangeDetail{
				{
					Path: pathFiles,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(2, "User/test.txt")},
					},
					Type: Removed,
				},
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(1, "User/test/")},
					},
					Type: Removed,
				},
			},
		},
		{
			name: "Add file and folder in sender",
			prev: senderFilesAndFolders(
				[]config.Resource{
					resource(2, "User/test.txt"),
				},
				[]config.Resource{
					resource(1, "User/test/"),
				},
			),
			curr: senderFilesAndFolders(
				[]config.Resource{
					resource(2, "User/test.txt"),
					resource(4, "User/test.txt"),
				},
				[]config.Resource{
					resource(1, "User/test/"),
					resource(3, "User/test/"),
				},
			),
			want: []ChangeDetail{
				{
					Path: pathFiles,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(4, "User/test.txt")},
					},
					Type: Added,
				},
				{
					Path: pathFolder,
					Value: Change[int]{
						ChangeKey:      config.FieldResource,
						PrimaryKey:     -1,
						ResourceValues: []config.Resource{resource(3, "User/test/")},
					},
					Type: Added,
				},
			},
		},
		{
			name: "Add peer addr in receiver",
			prev: receiverPeerAddr(
				peerAddr(
					"localhost:3000",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:3001",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:3002",
					"./downloads",
					1, 2, 3,
				),
			),
			curr: receiverPeerAddr(
				peerAddr(
					"localhost:3000",
					"./downloads",
					1, 2, 3, 4, 5,
				),
				peerAddr(
					"localhost:3001",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:3002",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:3003",
					"./downloads",
					1, 2, 3,
				),
			),
			want: []ChangeDetail{
				{
					Path: pathPeerAddr,
					Value: Change[string]{
						ChangeKey:  config.FieldPeerAddr,
						PrimaryKey: "",
						PeerAddrValues: []config.PeerAddr{
							peerAddr(
								"localhost:3003",
								"./downloads",
								1, 2, 3,
							),
						},
					},
					Type: Added,
				},
				{
					Path: pathPeerAddr,
					Value: Change[string]{
						ChangeKey:  config.FieldRequestedResource,
						PrimaryKey: "localhost:3000",
						Intarray:   []int{4, 5},
					},
					Type: Modified,
				},
			},
		},
		{
			name: "Remove peer addr in receiver",
			prev: receiverPeerAddr(
				peerAddr(
					"localhost:3001",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:3002",
					"./downloads",
					1, 2, 3,
				),
			),
			curr: receiverPeerAddr(

				peerAddr(
					"localhost:3001",
					"./downloads",
					1, 2, 3,
				),
			),
			want: []ChangeDetail{
				{
					Path: pathPeerAddr,
					Value: Change[string]{
						ChangeKey:  config.FieldPeerAddr,
						PrimaryKey: "",
						PeerAddrValues: []config.PeerAddr{
							peerAddr(
								"localhost:3002",
								"./downloads",
								1, 2, 3,
							),
						},
					},
					Type: Removed,
				},
			},
		},
		{
			name: "Modify field in receiver peer addr",
			prev: receiverPeerAddr(
				peerAddr(
					"localhost:3001",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"192.27.8.9:6789",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:5000",
					"./downloads",
					1, 2, 3,
				),
			),
			curr: receiverPeerAddr(

				peerAddr(
					"localhost:3001",
					"./no-downloads",
					1, 2, 3,
				),
				peerAddr(
					"192.27.8.9:6789",
					"./downloads",
					1, 2, 3,
				),
				peerAddr(
					"localhost:5000",
					"./downloads",
					1, 2, 3,
				),
			),
			want: []ChangeDetail{
				{
					Path: pathPeerAddr,
					Value: Change[string]{
						ChangeKey:   config.FieldSaveDir,
						PrimaryKey:  "localhost:3001",
						StringValue: ptr("./no-downloads"),
					},
					Type: Modified,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NewTraversalContext().DetectChanges(tc.prev, tc.curr)

			sort.Slice(got, func(i, j int) bool {
				return got[i].Path < got[j].Path
			})
			sort.Slice(tc.want, func(i, j int) bool {
				return tc.want[i].Path < tc.want[j].Path
			})

			diff := cmp.Diff(tc.want, got)
			if diff != "" {
				t.Errorf("DetectChanges() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
