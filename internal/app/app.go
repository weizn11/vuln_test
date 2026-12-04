package app

import (
	"context"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

type Application struct {
	Config config.Config
	server *Server
}

func New(cfg config.Config) (*Application, error) {
	srv, err := NewServer(cfg)
	if err != nil {
		return nil, err
	}
	return &Application{
		Config: cfg,
		server: srv,
	}, nil
}

func (a *Application) Run(ctx context.Context) error {
	return a.server.Run(ctx)
}

func (a *Application) Reset(ctx context.Context) error {
	return a.server.Reset(ctx)
}

func (a *Application) Close() error {
	return a.server.Close()
}
