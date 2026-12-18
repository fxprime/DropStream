package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type track struct {
	Name string
	Path string
}

// Expose only the receiver assets under the authenticated session prefix.
func (s *session) player(w http.ResponseWriter, r *http.Request) bool {
	path := strings.TrimPrefix(r.URL.Path, s.root)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
	switch path {
	case "events":
		w.Header().Set("Content-Type", "text/event-stream")
		if r.Method == "HEAD" {
			return true
		}
		s.streamQueue(w, r)
		return true
	case "queue.json":
		w.Header().Set("Content-Type", "application/json")
		w.Write(s.list.Load().queue)
		return true
	case "":
		path = "player.html"
	case "player.js", "player.css", "icon.png", "locales.js", "language.js":
	default:
		return false
	}
	data, err := assets.ReadFile("web/" + path)
	if err != nil {
		http.NotFound(w, r)
		return true
	}
	switch path {
	case "player.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case "player.js", "language.js", "locales.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case "player.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case "icon.png":
		w.Header().Set("Content-Type", "image/png")
	}
	w.Write(data)
	return true
}

// Each immutable snapshot owns its wakeup channel. A slow viewer skips
// superseded snapshots and reconnecting viewers always get the current one.
func (s *session) streamQueue(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	tick := time.NewTicker(12 * time.Second)
	defer tick.Stop()
	var last *snapshot
	for {
		current := s.list.Load()
		rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if current != last {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", current.queue); err != nil {
				return
			}
			last = current
		} else if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
			return
		}
		if rc.Flush() != nil {
			return
		}
		rc.SetWriteDeadline(time.Time{})
		select {
		case <-current.changed:
		case <-tick.C:
		case <-r.Context().Done():
			return
		}
	}
}
