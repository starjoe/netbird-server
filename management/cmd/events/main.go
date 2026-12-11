package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/netbirdio/netbird/management/server/selfhosted/traffic"
)

func main() {
	dir := os.Getenv(traffic.DataDirEnv)
	if dir == "" {
		log.Fatalf("%s is required", traffic.DataDirEnv)
	}
	address := os.Getenv("NB_SELFHOST_EVENTS_LISTEN")
	if address == "" {
		address = ":8080"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err = traffic.Serve(ctx, listener, dir); err != nil {
		log.Fatal(err)
	}
}
