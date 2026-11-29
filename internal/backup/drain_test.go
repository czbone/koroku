package backup

import (
	"context"
	"errors"
	"testing"

	"github.com/tricknotes/koroku/internal/drain"
)

// While koroku drains for an update (ARCHITECTURE 10.10), a run that would
// start on its own is refused, and one that is a step of a deployment goes
// on and is listed with it.
func TestDrainRefusesRunsThatStartOnTheirOwn(t *testing.T) {
	gate := &drain.Gate{}
	e := newEnv(t, func(o *Options) { o.Gate = gate })
	e.volume(blog, "uploads", nil)
	gate.Drain()

	if _, err := e.m.Start(context.Background(), TriggerManual); !errors.Is(err, drain.ErrDraining) {
		t.Fatalf("manual run while draining: %v", err)
	}
	if _, err := e.m.RunAll(context.Background(), TriggerScheduled); !errors.Is(err, drain.ErrDraining) {
		t.Fatalf("scheduled run while draining: %v", err)
	}
	if _, err := e.m.BackupApp(context.Background(), blog); err != nil {
		t.Fatalf("pre-deploy backup while draining: %v", err)
	}
	if got := gate.Active(); len(got) != 0 {
		t.Errorf("work left after the runs: %+v", got)
	}

	gate.Resume()
	run, err := e.m.Start(context.Background(), TriggerManual)
	if err != nil {
		t.Fatalf("manual run after the drain: %v", err)
	}
	if _, err := run.Wait(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := gate.Active(); len(got) != 0 {
		t.Errorf("work left after the run: %+v", got)
	}
}
