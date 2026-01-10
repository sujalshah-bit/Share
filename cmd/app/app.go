package app

import (
	"context"
	"fmt"
	"log"

	"github.com/sujalshah-bit/share/internal/cli"
	"github.com/sujalshah-bit/share/internal/config"
	"github.com/sujalshah-bit/share/internal/controller"

	"github.com/sujalshah-bit/share/internal/dispatcher"
	"github.com/sujalshah-bit/share/internal/scheduler"
	"github.com/sujalshah-bit/share/internal/server"
	tcpfetcher "github.com/sujalshah-bit/share/internal/transport/tcp_fetcher"
	"golang.org/x/sync/errgroup"
)

func InitApp(
	ctx context.Context,
	cfg, prevCfg *config.Config,
	ConfigFilePath *cli.ConfigFilePath,
) error {
	fmt.Println("[init] starting application initialization")

	notify := make(chan struct{}, 1)
	fmt.Println("[init] notify channel created")

	queue := make(chan config.PeerAddr)
	fmt.Println("[init] peer queue channel created")

	g, ctx := errgroup.WithContext(ctx)
	fmt.Println("[init] errgroup initialized")

	tcpServer, err := server.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("[init] TCP server created")

	ctrl := controller.NewController(ConfigFilePath)
	fmt.Println("[init] controller initialized")

	schd := scheduler.NewScheduler(cfg, prevCfg, ConfigFilePath, queue)
	fmt.Println("[init] scheduler initialized")

	fetcher := tcpfetcher.NewTCPFetcher()
	fmt.Println("[init] TCP fetcher initialized")

	dispatch := dispatcher.NewDispatcher(queue, 100, fetcher)
	fmt.Println("[init] dispatcher initialized")

	notify <- struct{}{}
	fmt.Println("[init] initial notify signal sent")

	g.Go(func() error {
		fmt.Println("[goroutine] TCP server starting")
		return tcpServer.Start(ctx)
	})

	g.Go(func() error {
		fmt.Println("[goroutine] dispatcher running")
		return dispatch.Run(ctx)
	})

	g.Go(func() error {
		fmt.Println("[goroutine] controller watcher running")
		return ctrl.Watch(ctx, notify)
	})

	g.Go(func() error {
		fmt.Println("[goroutine] scheduler running")
		return schd.Run(ctx, notify)
	})

	fmt.Println("[init] waiting for goroutines to finish")

	if err := g.Wait(); err != nil {
		fmt.Println("[error] errgroup returned error:", err)
		return err
	}

	fmt.Println("[shutdown] application exited cleanly")
	return nil
}
