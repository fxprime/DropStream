package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type fragment struct {
	pos     int64
	seconds float64
}
type fetchBlock func(int64, int64) ([]byte, error)

var u32 = binary.BigEndian.Uint32

// Read either version of the ISO movie/media header, including 64-bit durations.
func mp4Clock(data []byte, kind string) (float64, float64) {
	i := bytes.Index(data, []byte(kind))
	if i < 4 || len(data)-i < 36 {
		return 0, 0
	}
	box := data[i:]
	at := 16
	if box[4] > 1 {
		return 0, 0
	}
	if box[4] == 1 {
		at = 24
	}
	rate := float64(u32(box[at:]))
	if rate == 0 {
		return 0, 0
	}
	ticks := uint64(u32(box[at+4:]))
	if box[4] == 1 {
		ticks = binary.BigEndian.Uint64(box[at+4:])
	}
	if ticks >= 0xffffffff && box[4] != 1 {
		return rate, 0
	}
	return rate, float64(ticks) / rate
}

// Only fast-path fragments with movie-relative decode timestamps and
// moof-relative data offsets. Other layouts use FFmpeg's normal seek.
func nextFragment(buf []byte, base int64, rate float64, track uint32) (fragment, uint32, bool) {
	if rate <= 0 {
		return fragment{}, 0, false
	}
	for len(buf) >= 64 {
		i := bytes.Index(buf, []byte("moof"))
		if i < 0 {
			return fragment{}, 0, false
		}
		if i >= 4 && len(buf)-i >= 60 && string(buf[i+8:i+12]) == "mfhd" {
			end := min(len(buf), i+192)
			b := buf[i:end]
			h := bytes.Index(b, []byte("tfhd"))
			d := bytes.Index(b, []byte("tfdt"))
			if h > 0 && d > h && d+16 <= len(b) && u32(b[h+4:])&0x020000 != 0 {
				id := u32(b[h+8:])
				if track == 0 || track == id {
					ticks := uint64(u32(b[d+8:]))
					if b[d+4] == 1 {
						ticks = binary.BigEndian.Uint64(b[d+8:])
					}
					return fragment{base + int64(i) - 4, float64(ticks) / rate}, id, true
				}
			}
		}
		buf = buf[i+4:]
		base += int64(i + 4)
	}
	return fragment{}, 0, false
}

// Search sparse windows instead of walking the entire file to locate a
// fragment. The player only needs to decode the gap from it to the target.
func fragmentStart(head []byte, size int64, target float64, fetch fetchBlock) (int64, fragment, bool) {
	rate, _ := mp4Clock(head, "mdhd")
	first, id, ok := nextFragment(head, 0, rate, 0)
	if !ok || first.pos >= size || first.seconds != 0 || !bytes.Contains(head[:first.pos], []byte("mvex")) {
		return 0, fragment{}, false
	}
	lo, hi := first.pos, size
	best := first
	for n := 0; n < 22 && hi-lo > 64 && target-best.seconds > 5; n++ {
		mid := lo + (hi-lo)/2
		var next fragment
		var found bool
		for pos := mid; pos < hi && pos-mid < 8<<20; {
			length := min(int64(1<<20), size-pos, hi-pos+256)
			if length < 256 {
				break
			}
			data, err := fetch(pos, length)
			if err != nil {
				return 0, fragment{}, false
			}
			next, _, found = nextFragment(data, pos, rate, id)
			if found {
				break
			}
			pos += length - 192
		}
		if !found || next.seconds > target {
			hi = mid
			continue
		}
		if next.seconds >= best.seconds {
			best = next
		}
		lo = next.pos + 8
	}
	return first.pos, best, target-best.seconds < 30
}

func durationResponse(w http.ResponseWriter, ctx context.Context, bin, url string, head []byte, baseArgs []string) {
	_, duration := mp4Clock(head, "mvhd")
	if duration <= 0 || duration > 604800 {
		name := "ffprobe"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		ctx, cancel := context.WithTimeout(ctx, 24*time.Second)
		defer cancel()
		args := append([]string{}, baseArgs[1:]...)
		args = append(args, "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", url)
		if raw, err := exec.CommandContext(ctx, filepath.Join(filepath.Dir(bin), name), args...).Output(); err == nil {
			duration, _ = strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		} else {
			duration = 0
		}
	}
	if !(duration > 0 && duration <= 604800) {
		w.WriteHeader(422)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, strconv.FormatFloat(duration, 'f', 3, 64))
}
