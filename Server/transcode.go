package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// The browser player requests this route after a playback failure. The original
// resource remains byte-range seekable for VLC and direct browser playback.
var encoders = make(chan struct{}, 2)
var probes = make(chan struct{}, 2)

// Older FFmpeg builds lack initial_burst. Keep those installations usable.
var supportsBurst = sync.OnceValue(func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	help, _ := exec.CommandContext(ctx, encoderBinary(), "-hide_banner", "-h", "full").Output()
	return bytes.Contains(help, []byte("-readrate_initial_burst"))
})

func encoderBinary() string {
	for _, candidate := range []string{"ffmpeg", "/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg", "/usr/bin/ffmpeg"} {
		if p, err := exec.LookPath(candidate); err == nil && filepath.IsAbs(p) {
			return p
		}
	}
	return ""
}

func (s *session) transcode(w http.ResponseWriter, r *http.Request, v video) {
	if imageTypes[filepath.Ext(r.URL.Path)] != "" {
		http.NotFound(w, r)
		return
	}
	bin := encoderBinary()
	if bin == "" {
		w.WriteHeader(503)
		return
	}
	query := r.URL.Query()
	probe := query.Get("browser") == "duration"
	slots := encoders
	if probe {
		slots = probes
		w.Header().Set("Content-Type", "text/plain")
	} else {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.Header().Set("Accept-Ranges", "none")
	if r.Method == "HEAD" {
		return
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-r.Context().Done():
		return
	case <-time.After(1500 * time.Millisecond):
		w.WriteHeader(503)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	// Give FFmpeg a private seekable input, without LAN credentials, user
	// paths, or a whole-file copy. The route expires with this response.
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		w.WriteHeader(503)
		return
	}
	input := "/" + token()
	url := "http://" + l.Addr().String() + input
	start, _ := strconv.ParseFloat(query.Get("start"), 64)
	if !(start >= 0 && start < 604800) {
		start = 0
	}
	fetch := func(at, n int64) ([]byte, error) { return s.b.fetch(ctx, v.ID, at, n) }
	head, _ := fetch(0, min(v.Size, int64(65536)))
	var initEnd int64
	var frag fragment
	sequential := false
	if !probe && bytes.Contains(head, []byte("moof")) {
		initEnd, frag, sequential = fragmentStart(head, v.Size, start, fetch)
	}

	proxy := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(out http.ResponseWriter, req *http.Request) {
		if req.URL.Path != input || s.list.Load().routes[r.URL.Path].ID != v.ID {
			http.NotFound(out, req)
			return
		}
		out.Header().Set("Content-Type", "application/octet-stream")
		if sequential {
			out.Header().Set("Content-Length", strconv.FormatInt(initEnd+v.Size-frag.pos, 10))
			if req.Method != "HEAD" {
				io.Copy(out, io.MultiReader(bytes.NewReader(head[:initEnd]), &reader{ctx: req.Context(), b: s.b, v: v, pos: frag.pos}))
			}
			return
		}
		http.ServeContent(out, req, "media", time.Time{}, &reader{ctx: req.Context(), b: s.b, v: v})
	})}
	go proxy.Serve(l)
	defer proxy.Close()
	args := []string{"-nostdin", "-v", "error", "-protocol_whitelist", "http,tcp", "-format_whitelist", "mov,matroska,webm,avi,mpegts,mpeg,flv,asf,ogg,dv,mxf", "-rw_timeout", "30000000"}
	if probe {
		durationResponse(w, ctx, bin, url, head, args)
		return
	}
	if sequential {
		args = append(args, "-seekable", "0", "-analyzeduration", "500000", "-probesize", "512k")
	} else if start > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", start))
	}
	if supportsBurst() {
		// Decode just far enough ahead for playback, including any trimmed lead-in.
		burst := 12.0
		if sequential {
			burst += start - frag.seconds
		}
		args = append(args, "-readrate", "1", "-readrate_initial_burst", fmt.Sprintf("%.3f", burst))
	}
	args = append(args, "-i", url)
	if sequential && start > frag.seconds {
		args = append(args, "-ss", fmt.Sprintf("%.3f", start-frag.seconds))
	}
	args = append(args, "-map", "0:V:0", "-map", "0:a:0?", "-sn", "-dn", "-map_metadata", "-1", "-map_chapters", "-1", "-vf", "fps=30,scale=w='min(1920,iw)':h='min(1080,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2,format=yuv420p")
	software := []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "22", "-threads", "4"}
	codecs := [][]string{software}
	if runtime.GOOS == "darwin" {
		codecs = [][]string{{"-c:v", "h264_videotoolbox", "-b:v", "4500k", "-profile:v", "high"}, software}
	}
	for _, codec := range codecs {
		if ctx.Err() != nil {
			return
		}
		options := append(append([]string{}, args...), codec...)
		options = append(options, "-g", "30", "-bf", "0", "-c:a", "aac", "-ac", "2", "-ar", "48000", "-b:a", "160k", "-f", "mp4", "-movflags", "+frag_keyframe+empty_moov+default_base_moof", "pipe:1")
		procCtx, stop := context.WithCancel(ctx)
		cmd := exec.CommandContext(procCtx, bin, options...)
		pipe, e := cmd.StdoutPipe()
		if e != nil || cmd.Start() != nil {
			stop()
			continue
		}
		stream := bufio.NewReaderSize(pipe, 32768)
		// Wait for actual media, so encoder startup failures can retry in software.
		if _, e = stream.Peek(2048); e != nil {
			stop()
			cmd.Wait()
			continue
		}
		buf := make([]byte, 32768)
		sent := false
		for {
			n, readErr := stream.Read(buf)
			if n > 0 {
				if s.list.Load().routes[r.URL.Path].ID != v.ID {
					break
				}
				http.NewResponseController(w).SetWriteDeadline(time.Now().Add(2 * time.Minute))
				if _, e = w.Write(buf[:n]); e != nil {
					break
				}
				if !sent {
					http.NewResponseController(w).Flush()
					sent = true
				}
			}
			if readErr != nil {
				if readErr == io.EOF {
					cmd.Wait()
					stop()
					return
				}
				break
			}
		}
		stop()
		cmd.Wait()
		return
	}
	w.WriteHeader(502)
}
