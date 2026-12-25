package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/skip2/go-qrcode"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web
var assets embed.FS

type video struct {
	ID, Name string
	Size     int64
}
type update struct {
	IP    string
	PIN   bool
	Files []video
}
type snapshot struct {
	latest  uint64
	added   map[string]uint64
	entries []queueEntry
	routes  map[string]video
	body    string
	queue   []byte
	changed chan struct{}
}
type session struct {
	root, base, pin string
	server          *http.Server
	list            atomic.Pointer[snapshot]
	b               *bridge
}
type bridge struct {
	ws      *websocket.Conn
	write   sync.Mutex
	pending sync.Map
	seq     atomic.Uint32
	slots   chan struct{}
}

func token() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func (b *bridge) send(v any) error {
	b.write.Lock()
	defer b.write.Unlock()
	b.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return b.ws.WriteJSON(v)
}

// Each read asks the controller tab for a slice, never a filesystem path.
func (b *bridge) fetch(ctx context.Context, id string, offset, n int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	select {
	case b.slots <- struct{}{}:
		defer func() { <-b.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	key := b.seq.Add(1)
	ch := make(chan []byte, 1)
	b.pending.Store(key, ch)
	defer b.pending.Delete(key)
	if err := b.send(map[string]any{"read": key, "id": id, "offset": offset, "length": n}); err != nil {
		return nil, err
	}
	select {
	case data := <-ch:
		if int64(len(data)) != n {
			return nil, io.ErrUnexpectedEOF
		}
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type reader struct {
	ctx context.Context
	b   *bridge
	v   video
	pos int64
	buf []byte
}

func (r *reader) Seek(off int64, whence int) (int64, error) {
	switch whence {
	case io.SeekEnd:
		off += r.v.Size
	case io.SeekCurrent:
		off += r.pos
	case io.SeekStart:
	default:
		return 0, os.ErrInvalid
	}
	if off < 0 {
		return 0, os.ErrInvalid
	}
	r.pos = off
	r.buf = nil
	return off, nil
}
func (r *reader) Read(p []byte) (int, error) {
	if r.pos >= r.v.Size {
		return 0, io.EOF
	}
	if len(r.buf) == 0 {
		data, err := r.b.fetch(r.ctx, r.v.ID, r.pos, min(1<<20, r.v.Size-r.pos))
		if err != nil {
			return 0, err
		}
		r.buf = data
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	r.pos += int64(n)
	return n, nil
}

var imageTypes = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".gif": "image/gif", ".avif": "image/avif",
}

func (s *session) publish(files []video) {
	next := &snapshot{routes: map[string]video{}, changed: make(chan struct{})}
	previous := s.list.Load()
	next.added = make(map[string]uint64, len(files))
	if previous != nil {
		next.latest = previous.latest
	}
	queue := make([]track, 0, len(files))
	var m strings.Builder
	m.WriteString("#EXTM3U\n")
	for _, v := range files {
		ext := strings.ToLower(filepath.Ext(v.Name))
		if imageTypes[ext] == "" && !strings.Contains(" .mp4 .mov .mkv .m4v .avi .webm .ts .flv .wmv .mpg .mpeg .m2ts .3gp .ogv .mts .vob .mxf .dv .3g2 ", " "+ext+" ") {
			continue
		}
		if _, e := hex.DecodeString(v.ID); e != nil || len(v.ID) != 32 || v.Size <= 0 {
			continue
		}
		path := s.root + v.ID + ext
		if _, exists := next.routes[path]; exists {
			continue
		}
		var seq uint64
		if previous != nil {
			seq = previous.added[path]
		}
		if seq == 0 {
			next.latest++
			seq = next.latest
		}
		next.added[path] = seq
		next.routes[path] = v
		queue = append(queue, track{v.Name, path})
		line := fmt.Sprintf("#EXTINF:-1,%s\n%s%s\n", strings.Join(strings.Fields(v.Name), " "), s.base, path)
		m.WriteString(line)
		next.entries = append(next.entries, queueEntry{seq, line})
	}
	next.body = m.String()
	next.queue, _ = json.Marshal(queue)
	if old := s.list.Swap(next); old != nil {
		close(old.changed)
	}
}
func (s *session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	if !strings.HasPrefix(r.URL.Path, s.root) {
		http.NotFound(w, r)
		return
	}
	if s.pin != "" {
		u, p, ok := r.BasicAuth()
		if !ok || u != "drop" || subtle.ConstantTimeCompare([]byte(p), []byte(s.pin)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="DropStream"`)
			w.WriteHeader(401)
			return
		}
	}
	if s.player(w, r) {
		return
	}
	list := s.list.Load()
	if s.smartQueue(w, r, list) {
		return
	}
	if r.URL.Path == s.root+"playlist.m3u" {
		w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
		http.ServeContent(w, r, "playlist.m3u", time.Time{}, strings.NewReader(list.body))
		return
	}
	v, ok := list.routes[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if mode := r.URL.Query().Get("browser"); mode == "h264" || mode == "duration" {
		s.transcode(w, r, v)
		return
	}
	if mime := imageTypes[filepath.Ext(r.URL.Path)]; mime != "" {
		w.Header().Set("Content-Type", mime)
	}
	http.ServeContent(w, r, v.Name, time.Time{}, &reader{ctx: r.Context(), b: s.b, v: v})
}
func networks() map[string]string {
	ips := map[string]string{}
	all, _ := net.Interfaces()
	for _, i := range all {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip.To4() != nil && ip.IsPrivate() {
				ips[ip.String()] = i.Name
			}
		}
	}
	return ips
}
func qr(text string) string {
	p, _ := qrcode.Encode(text, qrcode.Medium, 360)
	return base64.StdEncoding.EncodeToString(p)
}
func (b *bridge) run() {
	defer b.ws.Close()
	b.ws.SetReadLimit(2 << 20)
	var s *session
	defer func() {
		if s != nil {
			s.server.Close()
		}
	}()
	b.send(map[string]any{"networks": networks()})
	for {
		kind, data, err := b.ws.ReadMessage()
		if err != nil {
			return
		}
		if kind == websocket.BinaryMessage {
			if len(data) >= 4 {
				if ch, ok := b.pending.LoadAndDelete(binary.BigEndian.Uint32(data)); ok {
					ch.(chan []byte) <- data[4:]
				}
			}
			continue
		}
		var u update
		if json.Unmarshal(data, &u) != nil {
			continue
		}
		if len(u.Files) == 0 {
			if s != nil {
				s.server.Close()
				s = nil
			}
			b.send(map[string]any{"stop": true, "networks": networks()})
			continue
		}
		if s == nil {
			if networks()[u.IP] == "" {
				b.send(map[string]string{"error": "network"})
				continue
			}
			l, e := net.Listen("tcp4", u.IP+":0")
			if e != nil {
				b.send(map[string]string{"error": "network"})
				continue
			}
			s = &session{base: "http://" + l.Addr().String(), root: "/" + token() + "/", b: b}
			if u.PIN {
				n, _ := rand.Int(rand.Reader, big.NewInt(900000))
				s.pin = fmt.Sprint(100000 + n.Int64())
			}
			s.publish(u.Files)
			s.server = &http.Server{Handler: s, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
			go s.server.Serve(l)
			url := s.base + s.root + "playlist.m3u"
			smart := s.base + s.root + "smart.m3u"
			b.send(map[string]string{"smartURL": smart, "smart": qr("vlc://" + smart), "smartHTTP": qr(smart), "page": s.base + s.root, "browser": qr(s.base + s.root), "url": url, "vlc": qr("vlc://" + url), "http": qr(url), "pin": s.pin})
		} else {
			s.publish(u.Files)
			b.send(map[string]bool{"updated": true})
		}
	}
}
func main() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	origin := "http://" + l.Addr().String()
	root := "/" + token() + "/"
	url := origin + root
	sub, _ := fs.Sub(assets, "web")
	files := http.StripPrefix(root, http.FileServer(http.FS(sub)))
	var busy atomic.Bool
	var last atomic.Int64
	last.Store(time.Now().Unix())
	go func() {
		for range time.Tick(5 * time.Second) {
			if !busy.Load() && time.Now().Unix()-last.Load() > 90 {
				os.Exit(0)
			}
		}
	}()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() || !strings.HasPrefix(r.URL.Path, root) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; connect-src ws://"+l.Addr().String()+"; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		if r.URL.Path == root+"control" {
			if r.Header.Get("Origin") != origin || !busy.CompareAndSwap(false, true) {
				http.Error(w, "Unavailable", 403)
				return
			}
			defer func() { last.Store(time.Now().Unix()); busy.Store(false) }()
			up := websocket.Upgrader{}
			ws, e := up.Upgrade(w, r, nil)
			if e == nil {
				b := bridge{ws: ws, slots: make(chan struct{}, 8)}
				b.run()
			}
			return
		}
		files.ServeHTTP(w, r)
	})
	fmt.Println(url)
	if os.Getenv("DROPSTREAM_NO_OPEN") == "" {
		switch runtime.GOOS {
		case "darwin":
			exec.Command("open", url).Start()
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		default:
			exec.Command("xdg-open", url).Start()
		}
	}
	http.Serve(l, handler)
}
