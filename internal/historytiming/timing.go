// Package historytiming provides opt-in, request-local timings for monthly
// history. Only fixed phase names are recorded, never request or row data.
package historytiming

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type key struct{}

// Trace is used synchronously on the request goroutine only.
type Trace struct {
	start, last time.Time
	phases      strings.Builder
}

func Start(ctx context.Context) (context.Context, *Trace) {
	now := time.Now()
	t := &Trace{start: now, last: now}
	return context.WithValue(ctx, key{}, t), t
}

func From(ctx context.Context) *Trace {
	t, _ := ctx.Value(key{}).(*Trace)
	return t
}

func (t *Trace) Mark(phase string) {
	if t == nil {
		return
	}
	now := time.Now()
	fmt.Fprintf(&t.phases, " %s_ms=%.3f", phase, float64(now.Sub(t.last))/float64(time.Millisecond))
	t.last = now
}
func (t *Trace) String() string {
	return fmt.Sprintf("total_ms=%.3f%s", float64(time.Since(t.start))/float64(time.Millisecond), t.phases.String())
}
