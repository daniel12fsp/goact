package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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

	fmt.Printf("my_bar started\n")
	fmt.Printf("Display: %s\n", cfg.Bar.Display)
	fmt.Printf("Position: %s\n", cfg.Bar.Position)
	fmt.Printf("Height: %d\n", cfg.Bar.Height)
	fmt.Printf("Modules: %v\n", cfg.Modules.Order)

	<-ctx.Done()
	fmt.Println("\nShutting down...")
}
