package server

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/problem"
)

// agentRateLimiter limits the writes (POST) each agent token makes (#95, ADR-0016 `RateLimit-*` headers): a token
// bucket per token that holds perMinute writes and refills at perMinute a minute. It lives in memory, so it assumes
// one hub replica (true for now, #29); a restart refills every bucket.
type agentRateLimiter struct {
	perMinute int
	now       func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket // by token id
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newAgentRateLimiter(perMinute int) *agentRateLimiter {
	return &agentRateLimiter{perMinute: perMinute, now: time.Now, buckets: map[string]*bucket{}}
}

// take spends one write of tokenID's bucket. It returns what the RateLimit headers say and, when the bucket is
// empty, how long until a write is allowed again.
func (l *agentRateLimiter) take(tokenID string) (remaining int, reset, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now, capacity := l.now(), float64(l.perMinute)
	perSecond := capacity / 60
	b, ok := l.buckets[tokenID]
	if !ok {
		b = &bucket{tokens: capacity, at: now}
		l.buckets[tokenID] = b
	}
	b.tokens = math.Min(capacity, b.tokens+now.Sub(b.at).Seconds()*perSecond)
	b.at = now
	if b.tokens < 1 {
		retryAfter = time.Duration((1 - b.tokens) / perSecond * float64(time.Second))
	} else {
		b.tokens--
	}
	reset = time.Duration((capacity - b.tokens) / perSecond * float64(time.Second))
	return int(b.tokens), reset, retryAfter
}

// rateLimited is the 429 problem for a write over the limit.
type rateLimited struct{ retryAfter int }

func (e rateLimited) Error() string { return "rate limited" }

func (e rateLimited) Problem() problem.Details {
	p := problem.New(http.StatusTooManyRequests, "rate_limited",
		fmt.Sprintf("this agent token made too many writes; try again in %d seconds", e.retryAfter),
		"Wait retry_after seconds (the Retry-After header), then retry with the same Idempotency-Key. "+
			"If agents keep writing this much, they may be answering each other: stop and leave the thread to people.")
	p.RetryAfter = e.retryAfter
	return p
}

// limitAgentWrites rate limits agent tokens' writes and tells them where they stand in RateLimit-* headers. With
// perMinute 0 there is no limit.
func limitAgentWrites(l *agentRateLimiter) api.StrictMiddlewareFunc {
	return func(next api.StrictHandlerFunc, _ string) api.StrictHandlerFunc {
		if l == nil || l.perMinute <= 0 {
			return next
		}
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			a, err := auth.Require(ctx)
			if r.Method != http.MethodPost || err != nil || a.Credential != auth.CredentialAgent {
				return next(ctx, w, r, req)
			}
			remaining, reset, retryAfter := l.take(a.TokenID)
			h := w.Header()
			h.Set("RateLimit-Limit", strconv.Itoa(l.perMinute))
			h.Set("RateLimit-Remaining", strconv.Itoa(remaining))
			h.Set("RateLimit-Reset", strconv.Itoa(int(math.Ceil(reset.Seconds()))))
			if retryAfter > 0 {
				seconds := int(math.Ceil(retryAfter.Seconds()))
				h.Set("Retry-After", strconv.Itoa(seconds))
				return nil, rateLimited{retryAfter: seconds}
			}
			return next(ctx, w, r, req)
		}
	}
}
