package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	MaxLoginFailures = 5
	LoginWindow      = 15 * time.Minute
	LoginBlock       = 15 * time.Minute

	// MaxRegistrations from one IP inside RegisterWindow (spec 027, RF-5).
	MaxRegistrations = 10
	RegisterWindow   = time.Hour
)

// RateLimiter blocks a key (an email or an IP) for block once it has max
// failures inside window (RF-9). Attempts still running count as possible
// failures, so simultaneous ones cannot pass the limit (spec 027, RF-1). It
// lives in memory: enough for a single API instance.
type RateLimiter struct {
	max           int
	window, block time.Duration
	now           func() time.Time

	mu       sync.Mutex
	settled  *sync.Cond // an attempt ended
	failures map[string][]time.Time
	pending  map[string]int
	blocked  map[string]time.Time
}

func newLimiter(max int, window, block time.Duration) *RateLimiter {
	l := &RateLimiter{max: max, window: window, block: block, now: time.Now,
		failures: map[string][]time.Time{}, pending: map[string]int{}, blocked: map[string]time.Time{}}
	l.settled = sync.NewCond(&l.mu)
	return l
}

// NewRateLimiter limits the failed logins.
func NewRateLimiter() *RateLimiter { return newLimiter(MaxLoginFailures, LoginWindow, LoginBlock) }

// newRegisterLimiter limits the registrations, failed or not (spec 027, RF-5).
func newRegisterLimiter() *RateLimiter {
	return newLimiter(MaxRegistrations, RegisterWindow, RegisterWindow)
}

// Begin opens an attempt for every key, or reports false if one is blocked.
// While the attempts running could use up what is left, it waits for them
// (spec 027, RF-2). The caller must close it with done, once.
func (l *RateLimiter) Begin(keys ...string) (done func(failed bool), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for {
		now, full := l.now(), false
		for _, k := range keys {
			if until, found := l.blocked[k]; found {
				if now.Before(until) {
					return nil, false
				}
				delete(l.blocked, k)
			}
			full = full || l.pending[k] > 0 && len(l.recent(k, now))+l.pending[k] >= l.max
		}
		if !full {
			break
		}
		l.settled.Wait()
	}
	for _, k := range keys {
		l.pending[k]++
	}
	return func(failed bool) { l.end(failed, keys) }, true
}

func (l *RateLimiter) end(failed bool, keys []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for _, k := range keys {
		if l.pending[k]--; l.pending[k] <= 0 {
			delete(l.pending, k)
		}
		if !failed {
			continue
		}
		recent := append(l.recent(k, now), now)
		if len(recent) >= l.max {
			l.blocked[k] = now.Add(l.block)
			delete(l.failures, k)
			continue
		}
		l.failures[k] = recent
	}
	l.settled.Broadcast()
}

// recent drops the failures of k outside the window.
func (l *RateLimiter) recent(k string, now time.Time) []time.Time {
	kept := l.failures[k][:0]
	for _, t := range l.failures[k] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, k)
		return nil
	}
	l.failures[k] = kept
	return kept
}

// Reset forgets the failures of a key after a successful login.
func (l *RateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func emailKey(email string) string { return "email:" + email }
func ipKey(ip string) string       { return "ip:" + ip }

// clientIP takes X-Real-IP (set by nginx) only when the proxy is trusted.
func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
