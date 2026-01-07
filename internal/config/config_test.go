package config

import (
	"fmt"
	"testing"
)

func TestConfigBuilder(t *testing.T) {
	t.Run("Config Builder test", func(t *testing.T) {
		config := NewConfigBuilder().
			WithFiles(
				Resource{ID: 1, Path: "/a"},
				Resource{ID: 2, Path: "/b"},
			).
			WithFolders(
				Resource{ID: 3, Path: "/c"},
			).
			WithPeerAddrs(
				PeerAddr{Addr: "1.1.1.1", RequestedResources: []int{1, 2, 3}, SaveDir: "/tmp"},
			).
			Build()
		fmt.Println(config)
	})
}
