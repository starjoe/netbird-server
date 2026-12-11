package traffic

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"

	flow "github.com/netbirdio/netbird/flow/proto"
	"github.com/netbirdio/netbird/management/server/selfhosted/flowconfig"
	"github.com/netbirdio/netbird/util/wsproxy"
	wsproxyserver "github.com/netbirdio/netbird/util/wsproxy/server"
)

// Serve receives reports and dispatches webhooks in the independent service.
// External TLS terminates at the deployment reverse proxy.
func Serve(ctx context.Context, listener net.Listener, dir string) error {
	if err := flowconfig.Validate(); err != nil {
		return err
	}
	s, err := Open(dir)
	if err != nil {
		return err
	}
	defer s.Close()
	directory := NewRemoteDirectory(dir)
	grpcServer := grpc.NewServer()
	flow.RegisterFlowServiceServer(grpcServer, &Receiver{Flows: s, Directory: directory})
	defer grpcServer.Stop()
	mux := http.NewServeMux()
	mux.Handle("/flow.FlowService/", grpcServer)
	mux.Handle(wsproxy.ProxyPath+wsproxy.FlowComponent, wsproxyserver.New(grpcServer).Handler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	server := &http.Server{Handler: mux, Protocols: protocols, ReadHeaderTimeout: 5 * time.Second}
	workerCtx, cancel := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		s.Run(workerCtx, &auditDelivery{store: s, directory: directory})
	}()
	defer func() { cancel(); <-workerDone }()
	stop := context.AfterFunc(ctx, func() { _ = server.Close() })
	defer stop()
	if err = server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
