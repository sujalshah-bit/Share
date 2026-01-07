package scheduler

import (
	"context"
	"fmt"
	"log"

	"github.com/sujalshah-bit/share/internal/cli"
	"github.com/sujalshah-bit/share/internal/config"
	diff "github.com/sujalshah-bit/share/internal/diff"
)

type Scheduler struct {
	cfg            *config.Config
	Prevcfg        *config.Config
	ConfigFilePath *cli.ConfigFilePath
	ctx            *diff.TraversalContext
}

func NewScheduler(cfg, Prevcfg *config.Config, ConfigFilePath *cli.ConfigFilePath) *Scheduler {
	return &Scheduler{
		cfg:            cfg,
		Prevcfg:        Prevcfg,
		ConfigFilePath: ConfigFilePath,
		ctx:            diff.NewTraversalContext(),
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
			// log.Println("Received the event Scheduler")
			if err := s.cfg.RefreshConfig(s.ConfigFilePath.Path); err != nil {
				return err
			}
			if s.cfg.Sender != nil {
				if err := s.cfg.Sender.Validate(); err != nil {
					log.Println("Rollback due to invalid in sender config", err)
					s.rollback()
					continue
				}
			}
			if s.cfg.Receiver != nil {
				if err := s.cfg.Receiver.Validate(); err != nil {
					log.Println("Rollback due to invalid in receiver config", err)
					s.rollback()
					continue
				}
			}

			change := s.ctx.DetectChanges(s.Prevcfg, s.cfg)
			for _, v := range change {
				fmt.Println(v)
			}
			s.Prevcfg = config.SetPrevConfig(s.cfg)
		}
	}
}

func (s *Scheduler) rollback() {
	s.cfg = config.RollbackToPrevConfig(s.Prevcfg)
}
