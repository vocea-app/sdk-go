package vocea

import (
	"context"
	"math"
	"math/rand"
	"time"
)

const (
	backoffBase    = 500 * time.Millisecond
	backoffMax     = 8 * time.Second
	maxRetryAfter  = 60 * time.Second
	settlementCode = "settlement_pending"
	idemInProgress = "idempotency_in_progress"
)

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func defaultJitter() float64 { return 0.5 + rand.Float64()*0.5 }

// backoff es la espera antes del reintento n (0, 1, ...):
// min(8 s, 0,5 s × 2^n) × aleatorio[0,5, 1,0).
func (c *Client) backoff(n int) time.Duration {
	d := time.Duration(math.Min(float64(backoffMax), float64(backoffBase)*math.Pow(2, float64(n))))
	return time.Duration(float64(d) * c.jitter())
}

// isSafeMethod: los métodos que se pueden repetir tras enviarse sin riesgo.
func isSafeMethod(m string) bool {
	return m == "GET" || m == "HEAD" || m == "PUT"
}
