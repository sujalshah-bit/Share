package api

import (
	"context"

	"github.com/sujalshah-bit/share/internal/config"
)

type Fetcher interface {
	Fetch(ctx context.Context, c config.PeerAddr) error
}
