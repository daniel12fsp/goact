package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"my_bar/internal/bar"
	"my_bar/internal/config"
	_ "my_bar/internal/module/datetime"
	_ "my_bar/internal/module/space"
	_ "my_bar/internal/module/workspace"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	cfg, err := config.LoadConfig("config/default.toml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	if err := config.ValidateConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Config validation failed: %v\n", err)
		os.Exit(1)
	}

	b := bar.New(cfg)
	if err := b.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start bar: %v\n", err)
		os.Exit(1)
	}
	defer b.Stop()

	if err := b.Run(ctx); err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Bar error: %v\n", err)
		os.Exit(1)
	}
}
