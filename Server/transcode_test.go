package main

import (
	"net/http/httptest"
	"testing"
)

func TestConversionAccess(t *testing.T) {
	s := &session{root: "/" + token() + "/", pin: "153842"}
	a, b := video{token(), "source.mp4", 4000}, video{token(), "photo.jpeg", 1234}
	s.publish([]video{a, b})
	for _, test := range []struct {
		file string
		auth bool
		want int
	}{
		{a.ID + ".mp4", false, 401},
		{b.ID + ".jpeg", true, 404},
		{"missing.mp4", true, 404},
	} {
		r := httptest.NewRequest("GET", s.root+test.file+"?browser=h264", nil)
		if test.auth {
			r.SetBasicAuth("drop", s.pin)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != test.want {
			t.Errorf("got %d want %d", w.Code, test.want)
		}
	}
}
