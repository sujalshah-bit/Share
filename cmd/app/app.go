package app

import (
	"context"
	"log"

	"github.com/sujalshah-bit/share/internal/cli"
	"github.com/sujalshah-bit/share/internal/config"
	"github.com/sujalshah-bit/share/internal/controller"
	"github.com/sujalshah-bit/share/internal/scheduler"
	"github.com/sujalshah-bit/share/internal/server"
	"golang.org/x/sync/errgroup"
)

func InitApp(ctx context.Context, cfg, prevCfg *config.Config, ConfigFilePath *cli.ConfigFilePath) error {
	notify := make(chan struct{}, 1)
	g, ctx := errgroup.WithContext(ctx)

	tcpServer, err := server.NewServer()
	if err != nil {
		log.Fatal(err)
	}
	ctrl := controller.NewController(cfg, prevCfg, ConfigFilePath)
	schd := scheduler.NewScheduler(cfg, prevCfg, ConfigFilePath)

	g.Go(func() error {
		return tcpServer.Start(ctx)
	})

	g.Go(func() error {
		return ctrl.Watch(ctx, notify)
	})

	g.Go(func() error {
		return schd.Run(ctx, notify)
	})

	if err := g.Wait(); err != nil {
		return err
	}
	return nil
}
