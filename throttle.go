package crawler

import (
	"context"
	"fmt"
	"time"
)

type FixedDelayThrottle struct{ Delay time.Duration }

func (t FixedDelayThrottle) Wait(ctx context.Context) error { return wait(ctx, t.Delay) }
func (FixedDelayThrottle) RecordResponseTime(time.Duration) {}

// AdaptiveThrottle averages the previous delay and measured response latency.
// Like queues and observers, one instance belongs to one active crawl.
type AdaptiveThrottle struct{ min, max, current time.Duration }

func NewAdaptiveThrottle(min, max time.Duration) (*AdaptiveThrottle, error) {
	if min < 0 || max < min {
		return nil, fmt.Errorf("invalid throttle bounds")
	}
	return &AdaptiveThrottle{min, max, min}, nil
}
func (t *AdaptiveThrottle) Wait(ctx context.Context) error { return wait(ctx, t.current) }
func (t *AdaptiveThrottle) RecordResponseTime(d time.Duration) {
	t.current = max(t.min, min(t.max, t.current/2+d/2))
}
