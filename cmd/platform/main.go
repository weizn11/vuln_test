package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: platform <serve|reset>")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "serve":
		if err := runServe(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "reset":
		if err := runReset(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(2)
	}
}

func runServe(args []string) error {
	cfg := config.Default()
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.IntVar(&cfg.HTTPPort, "http-port", cfg.HTTPPort, "HTTP listen port")
	fs.IntVar(&cfg.GRPCPort, "grpc-port", cfg.GRPCPort, "gRPC listen port")
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv, err := app.New(cfg)
	if err != nil {
		return err
	}
	defer srv.Close()

	return srv.Run(ctx)
}

func runReset(args []string) error {
	cfg := config.Default()
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	fs.IntVar(&cfg.HTTPPort, "http-port", cfg.HTTPPort, "HTTP listen port")
	fs.IntVar(&cfg.GRPCPort, "grpc-port", cfg.GRPCPort, "gRPC listen port")
	if err := fs.Parse(args); err != nil {
		return err
	}

	srv, err := app.New(cfg)
	if err != nil {
		return err
	}
	defer srv.Close()

	if err := srv.Reset(context.Background()); err != nil {
		return err
	}
	return nil
}

var errNotImplemented = errors.New("not implemented")
