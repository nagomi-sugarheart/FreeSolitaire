// フリーソリティア デスクトップ版
//
// The game pages are embedded in this program. It serves them on 127.0.0.1 and opens
// them in an app-style browser window (Microsoft Edge on Windows). When the window is
// closed the program exits, so nothing keeps running in the background.
package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

//go:embed web
var webFS embed.FS

const (
	// Fixed port: the saved game and stats (localStorage) belong to this address,
	// so keep it the same between launches.
	fixedPort = 47613
	signature = "FreeSolitaire-desktop"
)

// last time the page said it is still open (unix seconds)
var lastPing atomic.Int64

func main() {
	addr := fmt.Sprintf("127.0.0.1:%d", fixedPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Already running? Then just open another window on it.
		if isOurServer("http://" + addr) {
			openWindow("http://"+addr+"/", false)
			return
		}
		// Port used by something else: fall back to any free port (works, but saved data
		// will not carry over to the next launch).
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fatal("起動できませんでした: " + err.Error())
		}
	}
	url := "http://" + ln.Addr().String() + "/"

	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux := http.NewServeMux()
	mux.HandleFunc("/__alive", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, signature)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	go http.Serve(ln, mux)

	lastPing.Store(time.Now().Unix())
	// openWindow returns when the window it opened is closed (true), or right away when
	// it cannot tell (false); then we wait for the page to stop checking in.
	if openWindow(url, true) {
		return
	}
	idleLimit := heartbeatTimeout()
	for {
		time.Sleep(5 * time.Second)
		if time.Now().Unix()-lastPing.Load() > int64(idleLimit/time.Second) {
			return
		}
	}
}

// How long to keep serving after the page stops checking in. Generous, because browsers
// slow down timers in minimized windows.
func heartbeatTimeout() time.Duration {
	if s := os.Getenv("FREESOLITAIRE_IDLE_SECONDS"); s != "" {
		var n int
		if _, err := fmt.Sscan(s, &n); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 3 * time.Minute
}

func isOurServer(base string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(base + "/__alive")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 100))
	return string(b) == signature
}
