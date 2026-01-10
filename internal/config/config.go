package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v2"
)

// root level fields.
type Field int

const (
	_ Field = iota
	FieldPath
	FieldFilePath
	FieldFolderPath
	FieldSaveDir
	FieldPeerAddr
	FieldRequestedResource
	FieldResource
)

type Resource struct {
	ID   int    `yaml:"id"`
	Path string `yaml:"path"`
}

type PeerAddr struct {
	Addr               string `yaml:"address"`
	RequestedResources []int  `yaml:"requested_resources"`
	SaveDir            string `yaml:"save_dir"`
}

type ReceiverConfig struct {
	PeerAddr []PeerAddr `yaml:"peer_addr"`
}

type Sender struct {
	Paths Paths `yaml:"paths"`
}

type Paths struct {
	Files  []Resource `yaml:"files,omitempty"`
	Folder []Resource `yaml:"folders,omitempty"`
}

type Config struct {
	Sender   *Sender         `yaml:"sender,omitempty"`
	Receiver *ReceiverConfig `yaml:"receiver,omitempty"`
}

func NewConfig(configPath string) (*Config, *Config, error) {
	if configPath == "" {
		fmt.Print("config file path not specified\n")
		os.Exit(1)
	}

	cfg, err := load(configPath)
	if err != nil {
		return nil, nil, err
	}

	err = cfg.Validate()
	if err != nil {
		return nil, nil, err
	}

	// prevCfg := SetPrevConfig(cfg)
	prevCfg := &Config{}

	return cfg, prevCfg, nil
}

func (c *Config) Validate() error {
	// Config will be checked at runtime based on type.
	if c.Sender == nil && c.Receiver == nil {
		return fmt.Errorf("Peer needs at least one field to start ['Sender','Receiver']")
	}
	if c.Sender != nil {
		err := c.Sender.Validate()
		if err != nil {
			return err
		}
	}
	if c.Receiver != nil {
		err := c.Receiver.Validate()
		if err != nil {
			return err
		}
	}
	return nil
}

// Additional validation methods for runtime validation
func (s *Sender) Validate() error {
	if s == nil {
		return fmt.Errorf("sender is nil")
	}

	if s.Paths.IsEmpty() {
		return fmt.Errorf("sender.paths must contain either 'files' or 'folder' or both")
	}

	// Check for duplicate IDs
	seenIDs := make(map[int]bool)

	for _, file := range s.Paths.Files {
		if file.Path == "" {
			return fmt.Errorf("file resource path cannot be empty (id: %d)", file.ID)
		}
		if seenIDs[file.ID] {
			return fmt.Errorf("duplicate file resource id: %d", file.ID)
		}
		seenIDs[file.ID] = true
	}

	for _, folder := range s.Paths.Folder {
		if folder.Path == "" {
			return fmt.Errorf("folder resource path cannot be empty (id: %d)", folder.ID)
		}
		if seenIDs[folder.ID] {
			return fmt.Errorf("duplicate folder resource id: %d", folder.ID)
		}
		seenIDs[folder.ID] = true
	}

	return nil
}

func (p *Paths) IsEmpty() bool {
	return len(p.Files) == 0 && len(p.Folder) == 0
}

func (p *Paths) GetAllResources() []Resource {
	var resources []Resource
	resources = append(resources, p.Files...)
	resources = append(resources, p.Folder...)
	return resources
}
func (r *ReceiverConfig) GetAllPeerAddr() []PeerAddr {
	var PeerAddr []PeerAddr
	fmt.Print(r)
	// PeerAddr = append(PeerAddr, r.PeerAddr...)
	return PeerAddr
}

func (r *ReceiverConfig) Validate() error {
	if r == nil {
		return fmt.Errorf("receiver is not defined")
	}

	if len(r.PeerAddr) == 0 {
		return fmt.Errorf("receiver.peer_addr cannot be empty")
	}

	seenAddrs := make(map[string]bool)
	for i, peer := range r.PeerAddr {
		if peer.Addr == "" {
			return fmt.Errorf("receiver.peer_addr[%d].addr cannot be empty", i)
		}
		if seenAddrs[peer.Addr] {
			return fmt.Errorf("duplicate peer address: %s", peer.Addr)
		}
		seenAddrs[peer.Addr] = true

		if len(peer.RequestedResources) == 0 {
			return fmt.Errorf("receiver.peer_addr[%d].requested_resources cannot be empty", i)
		}

		seenIDs := make(map[int]bool, len(peer.RequestedResources))
		for j := 0; j < len(peer.RequestedResources); j++ {
			if seenIDs[peer.RequestedResources[j]] {
				return fmt.Errorf("duplicate resource id: %v", peer.RequestedResources[j])
			}
			seenIDs[peer.RequestedResources[j]] = true
		}
	}

	return nil
}

func (c *Config) RefreshConfig(configPath string) error {
	data, err := os.ReadFile(configPath)

	if err != nil {
		return err
	}
	newCfg := &Config{}
	if err := yaml.Unmarshal(data, newCfg); err != nil {
		return err
	}
	*c = *newCfg
	return nil
}

func load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)

	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func RollbackToPrevConfig(prev *Config) *Config {
	cfg := &Config{}

	if prev.Sender != nil {
		senderCopy := *prev.Sender
		cfg.Sender = &senderCopy
	}

	if prev.Receiver != nil {
		receiverCopy := *prev.Receiver

		// Deep copy slice
		receiverCopy.PeerAddr = append(
			[]PeerAddr(nil),
			prev.Receiver.PeerAddr...,
		)

		cfg.Receiver = &receiverCopy
	}

	return cfg
}

func SetPrevConfig(cfg *Config) *Config {
	prev := &Config{}

	if cfg.Sender != nil {
		senderCopy := *cfg.Sender
		prev.Sender = &senderCopy
	}

	if cfg.Receiver != nil {
		receiverCopy := *cfg.Receiver

		// Deep copy slice
		receiverCopy.PeerAddr = append(
			[]PeerAddr(nil),
			cfg.Receiver.PeerAddr...,
		)

		prev.Receiver = &receiverCopy
	}

	return prev
}

func GetPeerAddr(r *ReceiverConfig) []PeerAddr {
	if r == nil {
		return []PeerAddr{}
	}
	return r.PeerAddr
}
func GetFilePaths(s *Sender) []Resource {
	if s == nil {
		return []Resource{}
	}
	return s.Paths.Files
}
func GetFolderPaths(s *Sender) []Resource {
	if s == nil {
		return []Resource{}
	}
	return s.Paths.Folder
}
