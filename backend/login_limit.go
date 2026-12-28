package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	loginWindow     = 15 * time.Minute
	loginPerAddress = 5
	loginOverall    = 50 // stops guessing from many addresses at once
)

type attempts struct {
	count int
	until time.Time
}

// loginLimit counts failed sign-ins. Sessions that are already open keep working.
type loginLimit struct {
	mu        sync.Mutex
	addresses map[string]*attempts
	overall   attempts
}

// start records an attempt as failed before the password is checked, so
// simultaneous requests cannot pass the limit. It returns the time to wait.
func (l *loginLimit) start(address string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, found := range l.addresses {
		if !now.Before(found.until) {
			delete(l.addresses, key)
		}
	}
	if !now.Before(l.overall.until) {
		l.overall = attempts{until: now.Add(loginWindow)}
	}
	if l.overall.count >= loginOverall {
		return l.overall.until.Sub(now)
	}
	found := l.addresses[address]
	if found == nil {
		found = &attempts{until: now.Add(loginWindow)}
		l.addresses[address] = found
	}
	if found.count >= loginPerAddress {
		return found.until.Sub(now)
	}
	found.count++
	l.overall.count++
	return 0
}

func (l *loginLimit) succeeded(address string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.addresses, address)
	l.overall.count = max(0, l.overall.count-1)
}

// clientAddress uses the last X-Forwarded-For entry, which the reverse proxy
// itself adds. Only a proxy on a private address is believed.
func clientAddress(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	address, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	if address = address.Unmap(); address.IsPrivate() || address.IsLoopback() {
		forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if client, err := netip.ParseAddr(strings.TrimSpace(forwarded[len(forwarded)-1])); err == nil {
			address = client.Unmap()
		}
	}
	if address.Is6() { // one subscriber usually holds a whole /64
		if network, err := address.WithZone("").Prefix(64); err == nil {
			return network.String()
		}
	}
	return address.String()
}
