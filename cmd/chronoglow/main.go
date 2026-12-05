package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed ChronoGlow.html
var indexHTML []byte

func main() {
	port := flag.Int("port", 8765, "Local HTTP port (falls back to a free port if busy)")
	noOpen := flag.Bool("no-open", false, "Do not automatically open browser")
	forceBrowser := flag.Bool("browser", false, "Open in normal browser tab instead of standalone app window")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" && r.URL.Path != "/ChronoGlow.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(indexHTML)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "無法啟動本地伺服器: %v\n", err)
			os.Exit(1)
		}
	}

	actualAddr := ln.Addr().String()
	url := fmt.Sprintf("http://%s/", actualAddr)

	srv := &http.Server{
		Handler:           mux,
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

	appClosedCh := make(chan struct{})
	if !*noOpen {
		go func() {
			time.Sleep(150 * time.Millisecond)
			if waited := openApp(url, *forceBrowser); waited {
				close(appClosedCh)
			}
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigCh:
	case <-appClosedCh:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	fmt.Println("\n已停止 禪悅拾光 | ChronoGlow。")
}
