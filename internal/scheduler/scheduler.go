package scheduler

import (
	"context"
	"log"

	"github.com/sujalshah-bit/share/internal/cli"
	"github.com/sujalshah-bit/share/internal/config"
)

type Scheduler struct {
	cfg            *config.Config
	Prevcfg        *config.Config
	ConfigFilePath *cli.ConfigFilePath
}

func NewScheduler(cfg, Prevcfg *config.Config, ConfigFilePath *cli.ConfigFilePath) *Scheduler {
	return &Scheduler{
		cfg:            cfg,
		Prevcfg:        Prevcfg,
		ConfigFilePath: ConfigFilePath,
	}
}

// cfg.load(config file) -> cfg -> validate -> : rollback to previous one .
func (s *Scheduler) Run(ctx context.Context, notify <-chan struct{}) error {
	for {
		select {
		case <-ctx.Done():
			log.Println("Scheduler stopped")
			return nil

		case <-notify:
			log.Println("Received the event Scheduler")
			if err := s.cfg.RefreshConfig(s.ConfigFilePath.Path); err != nil {
				return err
			}
			if s.cfg.Sender != nil {
				if err := s.cfg.Sender.Validate(); err != nil {
					log.Println("Rollback due to invalid in sender config", err)
					s.rollback()
				}
			}
			if s.cfg.Receiver != nil {
				if err := s.cfg.Receiver.Validate(); err != nil {
					log.Println("Rollback due to invalid in receiver config", err)
					s.rollback()
				}
			}
		}
	}
}

func (s *Scheduler) rollback() {
	config.RollbackToPrevConfig(s.cfg, s.Prevcfg)
}
