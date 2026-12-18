package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Each continuation is a stateless cursor, independent of the viewer and
// playlist indices. Reordering a track never changes its insertion number.
type queueEntry struct {
	added uint64
	line  string
}

func (s *session) smartQueue(w http.ResponseWriter, r *http.Request, list *snapshot) bool {
	name := strings.TrimPrefix(r.URL.Path, s.root)
	var after uint64
	if name != "smart.m3u" {
		if !strings.HasPrefix(name, "more-") || !strings.HasSuffix(name, ".m3u") {
			return false
		}
		n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(name, "more-"), ".m3u"), 10, 64)
		if err != nil || n == 0 || n > list.latest {
			http.NotFound(w, r)
			return true
		}
		after = n
	}
	var body strings.Builder
	body.WriteString("#EXTM3U\n")
	found := false
	for _, entry := range list.entries {
		if entry.added > after {
			body.WriteString(entry.line)
			found = true
		}
	}
	// An empty continuation ends the queue instead of requesting itself forever.
	if found {
		fmt.Fprintf(&body, "#EXTINF:-1,DropStream · Smart Queue\n%smore-%d.m3u\n", s.base+s.root, list.latest)
	}
	w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
	http.ServeContent(w, r, "smart.m3u", time.Time{}, strings.NewReader(body.String()))
	return true
}
