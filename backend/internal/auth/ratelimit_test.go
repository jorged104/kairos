package auth

import (
	"net/http/httptest"
	"testing"
	"time"
)

func allowed(l *RateLimiter, keys ...string) bool {
	done, ok := l.Begin(keys...)
	if ok {
		done(false)
	}
	return ok
}

func fail(l *RateLimiter, key string) {
	if done, ok := l.Begin(key); ok {
		done(true)
	}
}

// Attempts that arrive together wait instead of passing the limit, and a
// success lets the next ones in (spec 027, RF-1, RF-2).
func TestRateLimiterCountsRunningAttempts(t *testing.T) {
	l := NewRateLimiter()
	var running []func(bool)
	for range MaxLoginFailures {
		done, ok := l.Begin("k")
		if !ok {
			t.Fatal("rejected with no failures")
		}
		running = append(running, done)
	}
	next := make(chan bool)
	begin := func() {
		done, ok := l.Begin("k")
		if ok {
			done(false)
		}
		next <- ok
	}
	go begin()
	select {
	case <-next:
		t.Fatal("a sixth simultaneous attempt did not wait")
	case <-time.After(50 * time.Millisecond):
	}
	running[0](false)
	if !<-next {
		t.Fatal("rejected after a success")
	}
	last, _ := l.Begin("k")
	go begin()
	for _, done := range append(running[1:], last) {
		done(true)
	}
	if <-next {
		t.Fatal("passed after five failures")
	}
	if len(l.pending) != 0 {
		t.Fatalf("pending = %v", l.pending)
	}
}

func TestIsLoopback(t *testing.T) {
	for url, want := range map[string]bool{
		"http://localhost:5173": true, "http://127.0.0.1:8081": true, "http://[::1]:80": true,
		"https://kairos.example.com": false, "http://192.168.1.10": false, "http://localhost.example.com": false,
	} {
		if isLoopback(url) != want {
			t.Errorf("%s = %v", url, !want)
		}
	}
}

func TestRateLimiterBlocksAfterFiveFailuresForFifteenMinutes(t *testing.T) {
	now := time.Now()
	l := NewRateLimiter()
	l.now = func() time.Time { return now }

	for range MaxLoginFailures - 1 {
		fail(l, "k")
	}
	if !allowed(l, "k") {
		t.Fatal("blocked after 4 failures")
	}
	fail(l, "k")
	if allowed(l, "k") || allowed(l, "other", "k") {
		t.Fatal("not blocked after 5 failures")
	}
	now = now.Add(LoginBlock - time.Second)
	if allowed(l, "k") {
		t.Fatal("unblocked before 15 minutes")
	}
	now = now.Add(2 * time.Second)
	if !allowed(l, "k") {
		t.Fatal("still blocked after 15 minutes")
	}
}

func TestRateLimiterForgetsOldFailures(t *testing.T) {
	now := time.Now()
	l := NewRateLimiter()
	l.now = func() time.Time { return now }
	for range MaxLoginFailures - 1 {
		fail(l, "k")
	}
	now = now.Add(LoginWindow + time.Second)
	fail(l, "k")
	if !allowed(l, "k") {
		t.Fatal("failures outside the 15-minute window counted")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Real-IP", "203.0.113.9")
	if got := clientIP(r, false); got != "10.0.0.1" {
		t.Errorf("untrusted proxy: %q", got)
	}
	if got := clientIP(r, true); got != "203.0.113.9" {
		t.Errorf("trusted proxy: %q", got)
	}
}
