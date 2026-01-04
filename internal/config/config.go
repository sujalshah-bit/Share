package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v2"
)

type Resource struct {
	ID   int `yaml:"ID"`
	Path string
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
			return fmt.Errorf("duplicate resource id: %d", file.ID)
		}
		seenIDs[file.ID] = true
	}

	for _, folder := range s.Paths.Folder {
		if folder.Path == "" {
			return fmt.Errorf("folder resource path cannot be empty (id: %d)", folder.ID)
		}
		if seenIDs[folder.ID] {
			return fmt.Errorf("duplicate resource id: %d", folder.ID)
		}
		seenIDs[folder.ID] = true
	}

	return nil
}

func (r *ReceiverConfig) Validate() error {
	if r == nil {
		return fmt.Errorf("receiver is not defined")
	}

	if len(r.PeerAddr) == 0 {
		return fmt.Errorf("receiver.peer_addr cannot be empty")
	}

	seenIDs := make(map[int]bool)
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

		for j := 0; j < len(peer.RequestedResources); j++ {
			if seenIDs[peer.RequestedResources[j]] {
				return fmt.Errorf("duplicate resource id: %v", peer.RequestedResources[j])
			}
			seenIDs[peer.RequestedResources[j]] = true
		}
	}

	return nil
}

type Paths struct {
	Files  []Resource `yaml:"files,omitempty"`
	Folder []Resource `yaml:"folder,omitempty"`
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
	prevCfg := &Config{}
	SetPrevConfig(cfg, prevCfg)

	return cfg, prevCfg, nil
}

func (c *Config) Validate() error {
	// Config will be checked at runtime based on type.
	if c.Sender == nil && c.Receiver == nil {
		return fmt.Errorf("Peer needs at least one field to start ['Sender','Receiver']")
	}
	return nil
}

func (c *Config) RefreshConfig(configPath string) error {
	data, err := os.ReadFile(configPath)

	if err != nil {
		return err
	}

	if err := yaml.Unmarshal(data, c); err != nil {
		return err
	}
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

func RollbackToPrevConfig(cfg *Config, prev *Config) {
	cfg.Sender = prev.Sender
	cfg.Receiver = prev.Receiver
}

func SetPrevConfig(cfg *Config, prevCfg *Config) {
	prevCfg.Sender = cfg.Sender
	prevCfg.Receiver = cfg.Receiver
}
