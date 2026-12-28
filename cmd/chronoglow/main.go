package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

//go:embed ChronoGlow.html
var indexHTML []byte

func generateSessionToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func isExistingInstance(addr string) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get("http://" + addr + "/api/ping")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func newAppHandler(sessionToken string, touch func(), onBye func()) http.Handler {
	injectedHTML := bytes.Replace(
		indexHTML,
		[]byte("<head>"),
		[]byte(fmt.Sprintf("<head>\n  <meta name=\"chrono-token\" content=\"%s\">", sessionToken)),
		1,
	)

	requireAuthPost := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return false
		}
		tok := r.Header.Get("X-Chrono-Token")
		if tok == "" {
			tok = r.URL.Query().Get("token")
		}
		if tok == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(sessionToken)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return false
		}
		return true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("chronoglow"))
	})
	mux.HandleFunc("/api/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuthPost(w, r) {
			return
		}
		touch()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuthPost(w, r) {
			return
		}
		onBye()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/notify", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuthPost(w, r) {
			return
		}
		touch()
		var req struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err == nil {
			if req.Title == "" {
				req.Title = "禪悅拾光 | ChronoGlow"
			}
			go sendNativeNotification(req.Title, req.Body)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" && r.URL.Path != "/ChronoGlow.html" {
			http.NotFound(w, r)
			return
		}
		touch()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(injectedHTML)
	})
	return mux
}

func main() {
	port := flag.Int("port", 8765, "Local HTTP port (falls back to a free port if busy)")
	noOpen := flag.Bool("no-open", false, "Do not automatically open browser")
	forceBrowser := flag.Bool("browser", false, "Open in normal browser tab instead of standalone app window")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if !*noOpen && isExistingInstance(addr) {
			openApp("http://"+addr+"/", *forceBrowser)
			return
		}
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "無法啟動本地伺服器: %v\n", err)
			os.Exit(1)
		}
	}

	initNotifier()
	defer cleanupNotifier()

	var hasConnected atomic.Bool
	var lastSeen atomic.Int64
	var byeAt atomic.Int64
	startedAt := time.Now()

	touch := func() {
		hasConnected.Store(true)
		lastSeen.Store(time.Now().UnixMilli())
		byeAt.Store(0)
	}
	onBye := func() {
		byeAt.Store(time.Now().UnixMilli())
	}

	sessionToken := generateSessionToken()
	handler := newAppHandler(sessionToken, touch, onBye)

	actualAddr := ln.Addr().String()
	url := fmt.Sprintf("http://%s/", actualAddr)

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "伺服器錯誤: %v\n", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("禪悅拾光 | ChronoGlow 已啟動：%s\n", url)
	fmt.Println("按 Ctrl+C 即可結束程式。")

	doneCh := make(chan struct{})
	if !*noOpen {
		go func() {
			time.Sleep(150 * time.Millisecond)
			openApp(url, *forceBrowser)
		}()

		go func() {
			ticker := time.NewTicker(1 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				nowMs := time.Now().UnixMilli()
				if !hasConnected.Load() {
					if time.Since(startedAt) > 60*time.Second {
						close(doneCh)
						return
					}
					continue
				}
				bye := byeAt.Load()
				seen := lastSeen.Load()
				if bye > 0 && bye >= seen && nowMs-bye > 4000 {
					close(doneCh)
					return
				}
				if nowMs-seen > 15000 {
					close(doneCh)
					return
				}
			}
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigCh:
	case <-doneCh:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	fmt.Println("\n已停止 禪悅拾光 | ChronoGlow。")
}
