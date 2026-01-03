package main

import (
	"log"

	"github.com/sujalshah-bit/share/internal/config"
	"github.com/sujalshah-bit/share/internal/flags"
	"github.com/sujalshah-bit/share/internal/server"
)

func main() {
	configPath := flags.Parse()
	_, _, err := config.NewConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	//TODO: controller
	//TODO: scheduler
	server.InitServer()
}
