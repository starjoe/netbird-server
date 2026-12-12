package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/netbirdio/netbird/management/server/selfhosted/traffic"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir := os.Getenv(traffic.DataDirEnv)
	if dir == "" {
		return fmt.Errorf("%s is required", traffic.DataDirEnv)
	}
	address := os.Getenv("NB_SELFHOST_EVENTS_LISTEN")
	if address == "" {
		address = ":8080"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return traffic.Serve(ctx, listener, dir)
}
