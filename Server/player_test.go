package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLiveQueue(t *testing.T) {
	s := &session{root: "/" + token() + "/", pin: "654321"}
	a := video{token(), "ตอน 1.mp4", 12}
	b := video{token(), "<b>Second</b>.mp4", 55}
	s.publish([]video{a})
	server := httptest.NewServer(s)
	defer server.Close()
	client := http.Client{Timeout: 4 * time.Second}
	get := func(path string, auth bool, status int) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("GET", server.URL+s.root+path, nil)
		if auth {
			req.SetBasicAuth("drop", s.pin)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			res.Body.Close()
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
		return res
	}
	for _, path := range []string{"", "events", "queue.json", "player.js", "player.css", "icon.png", "language.js", "locales.js"} {
		get(path, false, 401).Body.Close()
	}
	get("control", true, 404).Body.Close()
	get("app.js", true, 404).Body.Close()
	stream := get("events", true, 200)
	defer stream.Body.Close()
	scan := bufio.NewScanner(stream.Body)
	check := func(want ...video) {
		t.Helper()
		for scan.Scan() {
			if !strings.HasPrefix(scan.Text(), "data: ") {
				continue
			}
			var list []track
			if json.Unmarshal([]byte(scan.Text()[6:]), &list) != nil || len(list) != len(want) {
				t.Fatal("bad event")
			}
			for i, v := range want {
				if list[i].Name != v.Name || list[i].Path != s.root+v.ID+".mp4" {
					t.Fatal("wrong track")
				}
			}
			return
		}
		t.Fatal("missing event", scan.Err())
	}
	check(a)
	s.publish([]video{a, b})
	check(a, b)
	s.publish([]video{b, a})
	check(b, a)
	s.publish([]video{b})
	check(b)
	res := get("queue.json", true, 200)
	defer res.Body.Close()
	var list []track
	if json.NewDecoder(res.Body).Decode(&list) != nil || len(list) != 1 || list[0].Name != b.Name {
		t.Fatal("stale fallback")
	}
}
