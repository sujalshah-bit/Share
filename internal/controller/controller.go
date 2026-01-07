package controller

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/sujalshah-bit/share/internal/cli"
)

type Controller struct {
	ConfigFilePath *cli.ConfigFilePath
}

func NewController(ConfigFilePath *cli.ConfigFilePath) *Controller {
	return &Controller{
		ConfigFilePath: ConfigFilePath,
	}
}

func (c *Controller) Watch(ctx context.Context, notify chan<- struct{}) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	if err := watcher.Add(c.ConfigFilePath.ParentDir); err != nil {
		return err
	}

	debounce := time.NewTimer(0)
	<-debounce.C

	for {
		select {
		case <-ctx.Done():
			log.Println("Controller stopped")
			return nil

		case event := <-watcher.Events:
			if filepath.Base(event.Name) == c.ConfigFilePath.FileName {
				debounce.Reset(100 * time.Millisecond)
				// fmt.Print("File changed\n")
			}

		case <-debounce.C:
			select {
			case notify <- struct{}{}:
			default:
			}

		case err := <-watcher.Errors:
			return err
		}
	}
}
