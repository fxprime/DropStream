package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlaylist(t *testing.T) {
	s := &session{root: "/" + token() + "/", base: "http://192.0.2.10", pin: "123456"}
	get := func(path, pin string, code int) string {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		if pin != "" {
			r.SetBasicAuth("drop", pin)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("got %d, want %d", w.Code, code)
		}
		return w.Body.String()
	}
	a := video{token(), "ตอน 1.mp4", 122}
	b := video{token(), "B\n#EXTM3U.mkv", 999}
	s.publish([]video{a})
	url := s.root + "playlist.m3u"
	get(url, "", 401)
	get(url, "999999", 401)
	first := get(url, s.pin, 200)
	key := strings.TrimPrefix(strings.Split(first, "\n")[2], s.base)
	get(key, "", 401)
	get("/unknown", s.pin, 404)
	s.publish([]video{a, b})
	after := get(url, s.pin, 200)
	if !strings.HasPrefix(after, first) || strings.Contains(after, "\n#EXTM3U") || strings.Contains(after, "drop:"+s.pin) {
		t.Fatal("unsafe playlist")
	}
	s.publish([]video{b, a})
	if !strings.Contains(get(url, s.pin, 200), key) {
		t.Fatal("unstable URL")
	}
	s.publish([]video{b})
	get(key, s.pin, 404)
}
