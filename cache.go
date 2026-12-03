package go_go_github_badge

import (
	"strings"
	"sync"
	"time"
)

const badgeCacheLimit = 128

type badgeSnapshot struct {
	data      badgeData
	expiresAt time.Time
	ready     chan struct{}
}

var badgeCache = struct {
	sync.Mutex
	entries map[string]*badgeSnapshot
}{entries: make(map[string]*badgeSnapshot)}

func cachedBadge(username string) *badgeSnapshot {
	username = strings.ToLower(username)
	badgeCache.Lock()
	current := badgeCache.entries[username]
	if current != nil {
		if ready := current.ready; ready != nil {
			badgeCache.Unlock()
			<-ready
			return current
		}
		if time.Now().Before(current.expiresAt) {
			badgeCache.Unlock()
			return current
		}
	}

	// Publish the pending entry so HTML and JSON requests can share one refresh.
	current = &badgeSnapshot{ready: make(chan struct{})}
	badgeCache.entries[username] = current
	badgeCache.Unlock()

	data := loadBadge(username)
	lifetime := time.Hour
	if data.Profile == nil || data.Activity.CalendarUnavailable || data.Activity.StarsUnavailable {
		lifetime = time.Minute
	}

	badgeCache.Lock()
	current.data = data
	current.expiresAt = data.GeneratedAt.Add(lifetime)
	close(current.ready)
	current.ready = nil
	if len(badgeCache.entries) > badgeCacheLimit {
		// Only evict completed entries; in-flight refreshes still have waiters.
		for name, entry := range badgeCache.entries {
			if entry.ready == nil && entry != current {
				delete(badgeCache.entries, name)
				break
			}
		}
	}
	badgeCache.Unlock()
	return current
}
