// 相見積もり比較アプリ(デスクトップ版)の起動役。
//
// 画面(index.html)と読取りエンジン一式をこのexeの中に持ち、
// パソコンの中だけ(127.0.0.1)で小さなWebサーバーを立てて、
// Edge(無ければChrome、それも無ければ既定のブラウザ)をアプリ用ウィンドウで開く。
// 見積PDFの読取りはすべてそのウィンドウの中で行い、外部には何も送らない。
// ウィンドウを閉じると、このexeも自動で終了する。
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

//go:embed all:app
var appFiles embed.FS

const (
	appID        = "aimitsu-hikaku-desktop"
	fixedPort    = 47321            // 2回目の起動で「もう動いている」と分かるよう、まずこの番号を使う
	idleGrace    = 20 * time.Second // ウィンドウが全部閉じてから終了するまでの猶予(再読み込み対策)
	firstConnect = 3 * time.Minute  // 起動後、ウィンドウが一度もつながらない時に諦めるまで
)

var version = "dev" // ビルド時に -ldflags "-X main.version=..." で入れる

func main() {
	noBrowser := flag.Bool("no-browser", false, "ブラウザを開かない(動作確認用)")
	portFlag := flag.Int("port", fixedPort, "使うポート番号")
	flag.Parse()

	sub, err := fs.Sub(appFiles, "app")
	if err != nil {
		fatal("アプリの中身が壊れています: " + err.Error())
	}

	// すでに起動中なら、そのウィンドウをもう1つ開くだけで終わる
	existing := fmt.Sprintf("http://127.0.0.1:%d/", *portFlag)
	if isOurServer(existing) {
		if !*noBrowser {
			openAppWindow(existing)
		}
		return
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *portFlag))
	if err != nil { // その番号を他のソフトが使っている → 空いている番号で
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fatal("起動できませんでした(通信の準備に失敗): " + err.Error())
		}
	}
	url := "http://" + ln.Addr().String() + "/"

	life := newLifetime()
	mux := http.NewServeMux()
	mux.HandleFunc("/__id", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, appID+" "+version)
	})
	mux.HandleFunc("/__alive", life.handle)
	files := http.FileServer(http.FS(sub))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 外から(127.0.0.1以外の名前で)来た要求は受けない
		if h := strings.Split(r.Host, ":")[0]; h != "127.0.0.1" && h != "localhost" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// アプリを新しい版に入れ替えた時に古い画面が残らないように
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasSuffix(r.URL.Path, ".wasm") {
			w.Header().Set("Content-Type", "application/wasm")
		}
		files.ServeHTTP(w, r)
	}))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatal("動作中に問題が起きました: " + err.Error())
		}
	}()

	if *noBrowser {
		fmt.Println(url)
	} else {
		openAppWindow(url)
	}
	life.waitUntilDone()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

// isOurServer: そのアドレスで、このアプリがすでに動いているか
func isOurServer(url string) bool {
	c := &http.Client{Timeout: 700 * time.Millisecond}
	resp, err := c.Get(url + "__id")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	buf := make([]byte, 64)
	n, _ := resp.Body.Read(buf)
	return strings.HasPrefix(string(buf[:n]), appID)
}

// lifetime: 開いているウィンドウ(の接続)を数え、0のまま猶予が過ぎたら終了させる
type lifetime struct {
	mu        sync.Mutex
	clients   int
	connected bool
	lastZero  time.Time
	started   time.Time
}

func newLifetime() *lifetime {
	now := time.Now()
	return &lifetime{lastZero: now, started: now}
}

func (l *lifetime) handle(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no stream", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	l.mu.Lock()
	l.clients++
	l.connected = true
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.clients--
		if l.clients == 0 {
			l.lastZero = time.Now()
		}
		l.mu.Unlock()
	}()
	fmt.Fprint(w, "retry: 2000\n\n")
	fl.Flush()
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-r.Context().Done(): // ウィンドウが閉じられた
			return
		case <-t.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

func (l *lifetime) waitUntilDone() {
	for {
		time.Sleep(time.Second)
		l.mu.Lock()
		done := false
		if !l.connected {
			done = time.Since(l.started) > firstConnect
		} else if l.clients == 0 {
			done = time.Since(l.lastZero) > idleGrace
		}
		l.mu.Unlock()
		if done {
			return
		}
	}
}

func fatal(msg string) {
	showError("相見積もり比較アプリ", msg)
	os.Exit(1)
}
