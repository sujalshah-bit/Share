package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sujalshah-bit/share/cmd/app"
	"github.com/sujalshah-bit/share/internal/cli"
	"github.com/sujalshah-bit/share/internal/cli/flags"
	"github.com/sujalshah-bit/share/internal/config"
)

func main() {
	configPath := flags.Parse()
	ConfigFilePath, err := cli.ConfigFileComponents(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	config, pevConfig, err := config.NewConfig(ConfigFilePath.Path)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := app.InitApp(ctx, config, pevConfig, ConfigFilePath); err != nil {
		log.Println("application stopped:", err)
	}

	log.Println("shutdown complete")
}
