#!/usr/bin/env python3
"""一鍵於本地啟動 ChronoGlow 倒數計時器並自動開啟瀏覽器。"""

import http.server
import os
import socketserver
import threading
import webbrowser

PORT = 8765
DIRECTORY = os.path.dirname(os.path.abspath(__file__))


class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=DIRECTORY, **kwargs)


def main():
    socketserver.TCPServer.allow_reuse_address = True
    with socketserver.TCPServer(("127.0.0.1", PORT), Handler) as httpd:
        url = f"http://127.0.0.1:{PORT}/ChronoGlow.html"
        print(f"ChronoGlow 本地伺服器已啟動：{url}")
        print("按 Ctrl+C 即可停止伺服器。")
        threading.Timer(0.5, lambda: webbrowser.open(url)).start()
        try:
            httpd.serve_forever()
        except KeyboardInterrupt:
            print("\n已停止伺服器。")


if __name__ == "__main__":
    main()
