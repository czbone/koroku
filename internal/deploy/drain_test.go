package deploy

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tricknotes/koroku/internal/drain"
	"github.com/tricknotes/koroku/internal/runner"
	"github.com/tricknotes/koroku/internal/store"
)

// While koroku drains for an update (ARCHITECTURE 10.10), the deployment
// in progress is listed and goes on, a queued one waits, and a manual
// operation is refused.
func TestDrain(t *testing.T) {
	gate := &drain.Gate{}
	h := newHarness(t, func(o *Options) { o.Gate = gate })
	h.createApp("blog")
	h.start()
	ctx := context.Background()

	// The deployment holds in its start step until the test lets it go.
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	h.mu.Lock()
	h.onCompose = func(ctx context.Context, sub string, _ runner.Cmd) error {
		if sub == "up" {
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}
	h.mu.Unlock()
	first := h.enqueue("blog", shaA)
	<-started
	gate.Drain()
	active := gate.Active()
	if len(active) != 1 || active[0].What != "blog: deployment #1" {
		t.Fatalf("active = %+v", active)
	}

	// A deployment is still accepted, and waits for the restart.
	second := h.enqueue("blog", shaB)
	close(release)
	if d := h.wait(first.ID); d.Status != store.StatusSucceeded {
		t.Fatalf("the deployment in progress: %+v", d)
	}
	time.Sleep(100 * time.Millisecond)
	if d, _ := h.store.GetDeployment(ctx, second.ID); d.Status != store.StatusQueued {
		t.Fatalf("the deployment queued while draining: %+v", d)
	}
	if got := gate.Active(); len(got) != 0 {
		t.Fatalf("active after the deployment = %+v", got)
	}

	// Nothing else starts.
	app := h.reload("blog")
	if err := h.engine.Stop(ctx, app); !errors.Is(err, ErrDraining) {
		t.Errorf("Stop while draining: %v", err)
	}
	if _, err := h.engine.RunTask(ctx, app, TaskSpec{Service: "web", Command: "true"}); !errors.Is(err, ErrDraining) {
		t.Errorf("RunTask while draining: %v", err)
	}

	// Canceling the drain lets the queued deployment run.
	gate.Resume()
	h.engine.Notify()
	if d := h.wait(second.ID); d.Status != store.StatusSucceeded {
		t.Fatalf("the deployment after the drain: %+v", d)
	}
	if err := h.engine.Stop(ctx, h.reload("blog")); err != nil {
		t.Errorf("Stop after the drain: %v", err)
	}
}
