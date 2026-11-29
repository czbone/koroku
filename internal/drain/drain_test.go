package drain

import (
	"errors"
	"testing"
	"time"
)

func TestGate(t *testing.T) {
	now := time.Date(2026, 11, 29, 3, 0, 0, 0, time.UTC)
	g := &Gate{Now: func() time.Time { return now }}

	deploy, err := g.Begin("blog: deployment #3")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	g.Drain()
	if !g.Draining() {
		t.Fatal("not draining after Drain")
	}
	if _, err := g.Begin("blog: task"); !errors.Is(err, ErrDraining) {
		t.Fatalf("Begin while draining: %v", err)
	}
	// A step that follows work in progress still registers.
	prepare := g.Hold("blog: point-in-time recovery setup")
	if got := g.Active(); len(got) != 2 || got[0].What != "blog: deployment #3" || got[1].What != "blog: point-in-time recovery setup" {
		t.Fatalf("active = %+v", got)
	}
	deploy()
	deploy() // a second call changes nothing
	prepare()
	if got := g.Active(); len(got) != 0 {
		t.Fatalf("active after done = %+v", got)
	}

	g.Resume()
	done, err := g.Begin("blog: task")
	if err != nil {
		t.Fatalf("Begin after Resume: %v", err)
	}
	done()
}

func TestNilGate(t *testing.T) {
	var g *Gate
	done, err := g.Begin("anything")
	if err != nil {
		t.Fatal(err)
	}
	done()
	g.Hold("anything")()
	g.Drain()
	if g.Draining() || g.Active() != nil {
		t.Fatal("a nil gate tracks nothing")
	}
}
