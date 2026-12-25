package main

import (
	"encoding/binary"
	"testing"
)

func TestClockVersions(t *testing.T) {
	for _, v := range []byte{0, 1} {
		b := make([]byte, 64)
		copy(b[4:], "mvhd")
		b[8] = v
		i := 20 + 8*int(v)
		binary.BigEndian.PutUint32(b[i:], 90000)
		if v == 1 {
			binary.BigEndian.PutUint64(b[i+4:], 90000*60000)
		} else {
			binary.BigEndian.PutUint32(b[i+4:], 90000*123)
		}
		if rate, d := mp4Clock(b, "mvhd"); rate != 90000 || d != []float64{123, 60000}[v] {
			t.Fatalf("v%d: %v %v", v, rate, d)
		}
	}
}
func TestSeekNearTarget(t *testing.T) {
	b := make([]byte, 1024*101)
	copy(b[4:], "mdhd")
	binary.BigEndian.PutUint32(b[20:], 1000)
	copy(b[64:], "mvex")
	for i := 0; i < 100; i++ {
		f := b[1024*(i+1):]
		copy(f[4:], "moof")
		copy(f[12:], "mfhd")
		copy(f[28:], "tfhd")
		binary.BigEndian.PutUint32(f[32:], 0x020000)
		binary.BigEndian.PutUint32(f[36:], 1)
		copy(f[44:], "tfdt")
		binary.BigEndian.PutUint32(f[52:], uint32(i*4000))
	}
	fetch := func(i, n int64) ([]byte, error) { return b[i : i+n], nil }
	for _, goal := range []float64{0, 202, 399} {
		init, f, ok := fragmentStart(b[:2048], int64(len(b)), goal, fetch)
		if !ok || init != 1024 || goal < f.seconds || goal-f.seconds > 5 || f.pos != 1024*(1+int64(f.seconds/4)) {
			t.Fatalf("seek %g: %+v", goal, f)
		}
	}
	b[1024+33] = 0
	if _, _, ok := fragmentStart(b[:2048], int64(len(b)), 200, fetch); ok {
		t.Fatal("absolute offset fragment accepted")
	}
}
