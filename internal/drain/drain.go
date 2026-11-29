// Package drain lets koroku finish its long-running work before it restarts
// for an update (ARCHITECTURE 10.10). Work registers with a Gate when it
// starts and leaves it when it ends; while the gate drains, new work is
// refused and the work in progress is listed until none is left.
package drain

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// ErrDraining is returned for work that does not start because koroku is
// draining.
var ErrDraining = errors.New("koroku is about to restart for an update: no new work starts until then")

// Work is one piece of work in progress.
type Work struct {
	What  string    `json:"what"`
	Since time.Time `json:"since"`
}

// Gate tracks the work in progress. A nil *Gate admits everything and
// tracks nothing.
type Gate struct {
	// Now is the clock of Work.Since; time.Now when nil.
	Now func() time.Time

	mu       sync.Mutex
	draining bool
	next     int
	active   map[int]Work
}

// Begin registers work that may only start while the gate is open. It
// returns ErrDraining while the gate drains. done must be called once when
// the work ends.
func (g *Gate) Begin(what string) (done func(), err error) {
	if g == nil {
		return func() {}, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return nil, ErrDraining
	}
	return g.add(what), nil
}

// Hold registers work that goes on even while the gate drains: a step that
// follows work already in progress, or a request someone is waiting for.
func (g *Gate) Hold(what string) (done func()) {
	if g == nil {
		return func() {}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.add(what)
}

func (g *Gate) add(what string) func() {
	now := time.Now
	if g.Now != nil {
		now = g.Now
	}
	if g.active == nil {
		g.active = map[int]Work{}
	}
	g.next++
	id := g.next
	g.active[id] = Work{What: what, Since: now()}
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			delete(g.active, id)
			g.mu.Unlock()
		})
	}
}

// Drain refuses new work from now on.
func (g *Gate) Drain() {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.draining = true
	g.mu.Unlock()
}

// Resume admits new work again.
func (g *Gate) Resume() {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.draining = false
	g.mu.Unlock()
}

// Draining reports whether new work is refused.
func (g *Gate) Draining() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.draining
}

// Active lists the work in progress, oldest first.
func (g *Gate) Active() []Work {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	out := make([]Work, 0, len(g.active))
	for _, w := range g.active {
		out = append(out, w)
	}
	g.mu.Unlock()
	slices.SortStableFunc(out, func(a, b Work) int {
		if c := a.Since.Compare(b.Since); c != 0 {
			return c
		}
		if a.What < b.What {
			return -1
		}
		if a.What > b.What {
			return 1
		}
		return 0
	})
	return out
}
