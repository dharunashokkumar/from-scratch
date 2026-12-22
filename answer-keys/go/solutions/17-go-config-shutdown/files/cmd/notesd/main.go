// Command notesd runs Anu's notes API.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/notesapi"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := notesapi.LoadConfig(os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		return 1
	}

	ready := make(chan string, 1)
	errc := make(chan error, 1)
	go func() { errc <- notesapi.Run(ctx, cfg, notesapi.Routes(time.Second), ready) }()

	select {
	case addr := <-ready:
		fmt.Fprintln(os.Stderr, "listening on", addr)
	case err := <-errc:
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if err := <-errc; err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Fprintln(os.Stderr, "shutdown complete")
	return 0
}
