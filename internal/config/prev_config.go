package config

type PrevConfig struct {
	Sender   *Sender         `yaml:"sender,omitempty"`
	Receiver *ReceiverConfig `yaml:"receiver,omitempty"`
}

func SetPrevConfig(cfg *Config, prevCfg *PrevConfig) {
	prevCfg.Sender = cfg.Sender
	prevCfg.Receiver = cfg.Receiver
}
