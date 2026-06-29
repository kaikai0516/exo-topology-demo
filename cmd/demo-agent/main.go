package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"exo-topology-demo/internal/agent"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	server, err := parseServer(args)
	if err != nil {
		return err
	}
	reporter := agent.NewReporter(server, agent.NewCollector())
	reporter.SetErrorHandler(func(err error) {
		log.Printf("heartbeat: %v", err)
	})
	err = reporter.Run(ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func parseServer(args []string) (string, error) {
	flags := flag.NewFlagSet("demo-agent", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	server := flags.String("server", "", "center server URL")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if strings.TrimSpace(*server) == "" {
		return "", errors.New("--server is required")
	}
	parsed, err := url.Parse(*server)
	if err != nil {
		return "", fmt.Errorf("invalid --server: %w", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", errors.New("--server must be an http(s) URL with a host")
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}
