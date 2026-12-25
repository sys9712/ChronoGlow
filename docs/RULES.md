# RULES.md — 禪悅拾光 | ChronoGlow AI 開發規範

> 每次開新對話請先讀此檔；保持精簡、不偏離架構紅線。

## 1. 絕對紅線（不可破壞）
- **零雲端後端**：純本機離線運作，禁止引入遠端 API、帳號系統、資料庫伺服器或外部追蹤遙測。
- **零外部 CDN**：執行檔與 `ChronoGlow.html` 必須 100% 離線可跑，不可依賴外部 JS/CSS CDN（Tailwind 由 `build.sh` 離線內嵌）。
- **單一前端真實來源**：所有 UI 與邏輯只改 `src/index.html`；禁止直接手改 `dist/ChronoGlow.html` 或 `cmd/chronoglow/ChronoGlow.html`。
- **本機 API 安全**：`cmd/chronoglow/main.go` 的控制端點（`/api/heartbeat`、`/api/bye`、`/api/notify`）必須維持 `POST` + `X-Chrono-Token`（或 `sendBeacon` `?token=`）驗證，不可裸露給任意網頁呼叫。
- **資料持久化原則**：大型二進位資料（如自定 MP3）只存 `IndexedDB`（`ChronoGlowAudioDB`），禁止塞入 `localStorage` 以免撞破 5MB 上限導致設定與歷史紀錄遺失。

## 2. 技術棧與命名規範
- **前端**：HTML5 + Tailwind CSS（離線版）+ Vanilla JavaScript + Web Audio API + Web Speech API + Wake Lock API + `localStorage` / `IndexedDB`。
- **桌面啟動器**：Go `1.24`（`go.mod` 零外部相依，僅用標準庫 + Win32/WinRT 系統呼叫），位於 `cmd/chronoglow/`。
  - Windows：`open_windows.go`、`notify_windows.go`（`//go:build windows`）
  - Linux / macOS：`open_other.go`、`notify_other.go`（`//go:build !windows`）
- **檔案歸屬**：
  - `src/index.html`：前端原始碼
  - `assets/`：`icon.png`、`icon.ico`
  - `scripts/verify_frontend.mjs`：前端語法與安全不變量檢查
  - `docs/`：專案文件（`RULES.md`、`ARCHITECTURE.md`、`DECISIONS.md`、`TASKS.md`、`PRD.md`、使用手冊、規格書）
  - `dist/`：全平台編譯產物（由 `build.sh` 統一產出）

## 3. 溝通與交付習慣
- **先計畫再動手**：非瑣碎修改前先列出影響範圍（前端 / Go 啟動器 / Android / macOS / 文件）。
- **一次只改單一功能**：避免同一個 commit 混雜不相關重構，保持 diff 可讀。
- **交付前必跑驗證**：任何程式碼修改後必須執行：
  ```bash
  ./build.sh
  ```
  確認 `node scripts/verify_frontend.mjs` 與 `go test -v ./cmd/chronoglow/...` 全數通過，且產出全平台檔案無誤後才可回報完成。
- **雙邊同步**：確認驗證通過後，依需求推送至 Private GitHub（`sys9712/ChronoGlow`）並同步更新 Google Drive `到數計時器/`（`1YG-Jd2F2NoX7eJ9v0tVWpmiyM0wcv6Cu`）。
