package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSmartQueue(t *testing.T) {
	s := &session{root: "/" + token() + "/", base: "http://192.0.2.1", pin: "654321"}
	get := func(name string, auth bool, want int) string {
		t.Helper()
		r := httptest.NewRequest("GET", s.root+name, nil)
		if auth {
			r.SetBasicAuth("drop", s.pin)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s status %d", name, w.Code)
		}
		return w.Body.String()
	}
	a, b, c := video{token(), "a.mp4", 10}, video{token(), "b.mp4", 20}, video{token(), "c.mp4", 30}
	s.publish([]video{a, b})
	get("smart.m3u", false, 401)
	get("more-2.m3u", false, 401)
	get("more-99.m3u", true, 404)
	if !strings.Contains(get("smart.m3u", true, 200), "more-2.m3u") {
		t.Fatal("missing cursor")
	}
	if strings.Contains(get("playlist.m3u", true, 200), "more-") {
		t.Fatal("changed ordinary playlist")
	}
	s.publish([]video{b, a})
	if get("more-2.m3u", true, 200) != "#EXTM3U\n" {
		t.Fatal("reordered videos repeated")
	}
	s.publish([]video{c, b})
	body := get("more-2.m3u", true, 200)
	if strings.Contains(body, b.ID) || !strings.Contains(body, c.ID) || !strings.Contains(body, "more-3.m3u") {
		t.Fatal("wrong continuation")
	}
	if body != get("more-2.m3u", true, 200) {
		t.Fatal("viewer consumed another viewer's queue")
	}
	if get("more-3.m3u", true, 200) != "#EXTM3U\n" {
		t.Fatal("infinite continuation")
	}
}
