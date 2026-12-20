package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestImagePlaylist(t *testing.T) {
	s := &session{root: "/" + token() + "/", pin: "123456"}
	for ext, mime := range imageTypes {
		v := video{token(), "photo" + strings.ToUpper(ext), 100}
		s.publish([]video{v, {token(), "excluded.svg", 50}})
		if len(s.list.Load().routes) != 1 {
			t.Fatal("unexpected playlist entries")
		}
		path := s.root + v.ID + ext
		req := httptest.NewRequest("HEAD", path, nil)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != 401 {
			t.Fatal("missing authentication")
		}
		req.SetBasicAuth("drop", s.pin)
		req.Header.Set("Range", "bytes=10-19")
		w = httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != 206 || w.Header().Get("Content-Type") != mime || w.Header().Get("Content-Length") != "10" {
			t.Fatal(ext, w.Code, w.Header())
		}
	}
}
