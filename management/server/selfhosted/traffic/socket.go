package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/netbirdio/netbird/management/server/activity"
)

func listenPrivate(socket string) (*net.UnixListener, error) {
	if info, err := os.Lstat(socket); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("management socket path is occupied")
		}
		conn, err := net.DialTimeout("unix", socket, time.Second)
		if err == nil {
			conn.Close()
			return nil, fmt.Errorf("management socket is already in use")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, err
		}
		if err = os.Remove(socket); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(socket, 0600); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

type RemoteDirectory struct {
	client *http.Client
}

func NewRemoteDirectory(dir string) *RemoteDirectory {
	socket := filepath.Join(dir, socketFile)
	dialer := net.Dialer{Timeout: 2 * time.Second}
	return &RemoteDirectory{client: &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socket)
		}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (d *RemoteDirectory) Resolve(ctx context.Context, q reportLookup) (reportDirectory, error) {
	var result reportDirectory
	err := d.call(ctx, "/report", q, &result)
	if err == nil && result.AccountID == "" {
		err = errDirectory
	}
	return result, err
}

func (d *RemoteDirectory) auditPage(ctx context.Context, account string, offset int) ([]*activity.Event, error) {
	var events []*activity.Event
	err := d.call(ctx, "/audit", auditLookup{Account: account, Offset: offset}, &events)
	return events, err
}

func (d *RemoteDirectory) call(ctx context.Context, path string, input, output any) error {
	b, err := json.Marshal(input)
	if err != nil {
		return errDirectory
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://management"+path, bytes.NewReader(b))
	if err != nil {
		return errDirectory
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := d.client.Do(req)
	if err != nil {
		return errDirectory
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusForbidden {
		return errDenied
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(output) != nil {
		return errDirectory
	}
	return nil
}
