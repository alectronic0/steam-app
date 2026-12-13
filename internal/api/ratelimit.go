package api

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	idleAfter  = 10 * time.Minute
	maxClients = 50000
)

type client struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

// limiter allows each client IP a small burst of compares, then a steady trickle.
type limiter struct {
	mu        sync.Mutex
	clients   map[string]*client
	every     time.Duration
	burst     int
	lastSweep time.Time
}

func newLimiter(every time.Duration, burst int) *limiter {
	return &limiter{clients: map[string]*client{}, every: every, burst: burst}
}

func (l *limiter) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(clientIP(r), time.Now()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests, try again in a minute"})
			return
		}
		next(w, r)
	}
}

func (l *limiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)
	c, ok := l.clients[ip]
	if !ok {
		if len(l.clients) >= maxClients {
			return false // fail closed rather than grow without bound
		}
		c = &client{lim: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.clients[ip] = c
	}
	c.lastSeen = now
	return c.lim.AllowN(now, 1)
}

// sweep drops only idle clients; an idle client's bucket would be full again anyway.
func (l *limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	for ip, c := range l.clients {
		if now.Sub(c.lastSeen) > idleAfter {
			delete(l.clients, ip)
		}
	}
}

// clientIP uses RemoteAddr only, with IPv6 grouped by /64 so one host cannot rotate addresses: X-Forwarded-For is client-controlled. Under a Lambda
// Function URL the adapter sets RemoteAddr from requestContext.http.sourceIp.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host
	}
	if ip.To4() != nil {
		return ip.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
