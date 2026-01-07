package config

import (
	"fmt"

	"go.yaml.in/yaml/v2"
)

type ConfigBuilder struct {
	cfg *Config
}

func (cb *ConfigBuilder) ensureSender() {
	if cb.cfg.Sender == nil {
		cb.cfg.Sender = &Sender{}
	}
}

func (cb *ConfigBuilder) ensureReceiver() {
	if cb.cfg.Receiver == nil {
		cb.cfg.Receiver = &ReceiverConfig{}
	}
}

func (cb *ConfigBuilder) WithSender() *ConfigBuilder {
	cb.ensureSender()
	return cb
}
func (cb *ConfigBuilder) WithReceiver() *ConfigBuilder {
	cb.ensureReceiver()
	return cb
}
func (cb *ConfigBuilder) WithFiles(f ...Resource) *ConfigBuilder {
	cb.ensureSender()
	cb.cfg.Sender.Paths.Files = f
	return cb
}

func (cb *ConfigBuilder) WithFolders(f ...Resource) *ConfigBuilder {
	cb.ensureSender()
	cb.cfg.Sender.Paths.Folder = f
	return cb
}

func (cb *ConfigBuilder) WithPeerAddrs(p ...PeerAddr) *ConfigBuilder {
	cb.ensureReceiver()
	cb.cfg.Receiver.PeerAddr = p
	return cb
}
func (cb *ConfigBuilder) Build() *Config {
	return cb.cfg
}

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{cfg: &Config{}}
}

func (c *Config) String() string {
	if c == nil {
		return "<nil config>"
	}

	out := "Config:\n"

	if c.Sender != nil {
		out += "  Sender:\n"

		if len(c.Sender.Paths.Files) > 0 {
			out += "    Files:\n"
			for _, f := range c.Sender.Paths.Files {
				out += fmt.Sprintf("      - id=%d path=%s\n", f.ID, f.Path)
			}
		}

		if len(c.Sender.Paths.Folder) > 0 {
			out += "    Folders:\n"
			for _, f := range c.Sender.Paths.Folder {
				out += fmt.Sprintf("      - id=%d path=%s\n", f.ID, f.Path)
			}
		}
	}

	if c.Receiver != nil {
		out += "  Receiver:\n"
		for _, p := range c.Receiver.PeerAddr {
			out += fmt.Sprintf(
				"    - addr=%s saveDir=%s requested=%v\n",
				p.Addr,
				p.SaveDir,
				p.RequestedResources,
			)
		}
	}

	return out
}

func (c *Config) PrintYAML() {
	b, err := yaml.Marshal(c)
	if err != nil {
		fmt.Println("error marshaling config:", err)
		return
	}
	fmt.Println(string(b))
}
