package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

var AppVersion = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	rootCmd.Version = AppVersion
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}
