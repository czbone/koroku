package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/tricknotes/koroku/internal/drain"
)

// The control socket is where koroku upgrade and koroku drain reach the
// running koroku (ARCHITECTURE 10.10). It lives in the data directory, which
// only root can enter; the console's loopback port is no place for it, as
// Caddy forwards the internet to it.
const controlSocketName = "control.sock"

func controlSocketPath(dataDir string) string { return filepath.Join(dataDir, controlSocketName) }

// controlStatus is what the control socket answers.
type controlStatus struct {
	Version  string       `json:"version"`
	PID      int          `json:"pid"`
	Draining bool         `json:"draining"`
	Active   []drain.Work `json:"active"`
}

// controlHandler serves the control socket. notify wakes the deploy worker
// once the drain is canceled, so that a queued deployment starts at once.
func controlHandler(gate *drain.Gate, notify func(), version string, logger *slog.Logger) http.Handler {
	status := func(w http.ResponseWriter) {
		active := gate.Active()
		if active == nil {
			active = []drain.Work{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(controlStatus{
			Version: version, PID: os.Getpid(), Draining: gate.Draining(), Active: active,
		})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) { status(w) })
	mux.HandleFunc("POST /drain", func(w http.ResponseWriter, _ *http.Request) {
		if !gate.Draining() {
			logger.Info("draining for an update: no new work starts until koroku restarts")
		}
		gate.Drain()
		status(w)
	})
	mux.HandleFunc("POST /resume", func(w http.ResponseWriter, _ *http.Request) {
		if gate.Draining() {
			logger.Info("the drain was canceled: new work starts again")
		}
		gate.Resume()
		notify()
		status(w)
	})
	return mux
}

// listenControl opens the control socket. A socket file left behind by a
// koroku that did not stop cleanly is replaced.
func listenControl(path string) (net.Listener, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("remove the old control socket: %w", err)
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on the control socket: %w", err)
	}
	// The directory is root's only; the mode keeps the socket so as well.
	if err := os.Chmod(path, 0o600); err != nil {
		_ = l.Close()
		return nil, fmt.Errorf("restrict the control socket: %w", err)
	}
	return l, nil
}

// controlAPI is the running koroku as koroku upgrade and koroku drain see
// it.
type controlAPI interface {
	Status(ctx context.Context) (controlStatus, error)
	Drain(ctx context.Context) (controlStatus, error)
	Resume(ctx context.Context) (controlStatus, error)
}

// controlClient talks to the control socket.
type controlClient struct {
	http *http.Client
}

func newControlClient(path string) *controlClient {
	return &controlClient{http: &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", path)
			},
		},
	}}
}

func (c *controlClient) call(ctx context.Context, method, path string) (controlStatus, error) {
	req, err := http.NewRequestWithContext(ctx, method, "http://koroku"+path, nil)
	if err != nil {
		return controlStatus{}, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return controlStatus{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return controlStatus{}, fmt.Errorf("control socket: %s %s: %s", method, path, res.Status)
	}
	var st controlStatus
	if err := json.NewDecoder(res.Body).Decode(&st); err != nil {
		return controlStatus{}, fmt.Errorf("control socket: %w", err)
	}
	return st, nil
}

func (c *controlClient) Status(ctx context.Context) (controlStatus, error) {
	return c.call(ctx, http.MethodGet, "/status")
}

func (c *controlClient) Drain(ctx context.Context) (controlStatus, error) {
	return c.call(ctx, http.MethodPost, "/drain")
}

func (c *controlClient) Resume(ctx context.Context) (controlStatus, error) {
	return c.call(ctx, http.MethodPost, "/resume")
}
