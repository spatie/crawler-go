package crawler_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	crawler "github.com/spatie/crawler-go"
)

func TestThrottleTimingAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		throttle, err := crawler.NewAdaptiveThrottle(50*time.Millisecond, 200*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ latency, want time.Duration }{
			{150 * time.Millisecond, 100 * time.Millisecond}, {time.Second, 200 * time.Millisecond}, {0, 100 * time.Millisecond}, {0, 50 * time.Millisecond}, {0, 50 * time.Millisecond},
		} {
			throttle.RecordResponseTime(tc.latency)
			before := time.Now()
			if err := throttle.Wait(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := time.Since(before); got != tc.want {
				t.Fatalf("wait %s want %s", got, tc.want)
			}
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		before := time.Now()
		if err := throttle.Wait(ctx); !errors.Is(err, context.Canceled) || time.Since(before) != 0 {
			t.Fatalf("cancellation %v", err)
		}
		fixed := crawler.FixedDelayThrottle{Delay: 75 * time.Millisecond}
		before = time.Now()
		if err := fixed.Wait(context.Background()); err != nil || time.Since(before) != 75*time.Millisecond {
			t.Fatalf("fixed delay %v", err)
		}
	})
}
