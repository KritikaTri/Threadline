package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KritikaTri/streak/llm"
	"github.com/joho/godotenv"
)

func main() {
	prompt := flag.String("prompt", "Say hello in one short sentence.", "message to send to the selected provider")
	timeout := flag.Duration("timeout", 2*time.Minute, "maximum time for the entire stream")
	flag.Parse()
	if *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "timeout must be positive")
		os.Exit(1)
	}
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "could not load .env; check its syntax")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	if err := run(ctx, os.Stdout, *prompt); err != nil {
		fmt.Fprintf(os.Stderr, "\nLLM demo failed: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, output io.Writer, prompt string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var streamError error
	provider, err := llm.NewProviderFromEnv(llm.Options{
		HTTPClient: &http.Client{},
		OnStreamError: func(err error) {
			streamError = err
		},
	})
	if err != nil {
		return err
	}
	chunks, err := provider.StreamCompletion(ctx, []llm.Message{{Role: "user", Content: prompt}})
	if err != nil {
		return err
	}
	for chunk := range chunks {
		if _, err := fmt.Fprint(output, chunk); err != nil {
			return fmt.Errorf("write response: %w", err)
		}
	}
	if _, err := fmt.Fprintln(output); err != nil {
		return fmt.Errorf("write response: %w", err)
	}
	if streamError != nil {
		return streamError
	}
	return ctx.Err()
}
