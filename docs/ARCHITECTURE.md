# ARCHITECTURE.md — 禪悅拾光 | ChronoGlow 架構現況

## 1. 目錄結構
```text
ChronoGlow/
├── src/
│   └── index.html              # 單一前端真實來源（UI / CSS 主題 / 計時與規則引擎 / 音效振動）
├── cmd/chronoglow/
│   ├── main.go                 # Go 本機 HTTP 伺服器（127.0.0.1）、Token 注入、Heartbeat 自動退出
│   ├── main_test.go            # HTTP 路由與 CSRF Token 單元測試
│   ├── open_windows.go         # Windows 無 CMD 視窗獨立視窗啟動（Edge/Chrome --app）
│   ├── open_other.go           # Linux / macOS 瀏覽器與獨立視窗啟動
│   ├── notify_windows.go       # Windows WinRT ToastNotificationManager + Shell_NotifyIconW 備援
│   ├── notify_other.go         # Linux notify-send / macOS osascript 通知
│   ├── rsrc_windows_amd64.syso # Windows EXE 內嵌圖示資源
│   ├── icon.png                # 嵌入通知用圓角圖示（從 assets/icon.png 複製）
│   └── ChronoGlow.html         # 嵌入執行檔的離線網頁複本（由 build.sh 產生）
├── assets/                     # 原始高解析圖示（icon.png 512px / icon.ico 多尺寸）
│   └── vendor/tailwindcss.min.js # 離線 Tailwind CSS（build.sh 內嵌來源，不依賴 /tmp）
├── scripts/
│   └── verify_frontend.mjs     # 前端 <script> node --check 語法、安全與功能不變量檢查
├── docs/                       # 核心文件、規格書與使用手冊
├── dist/                       # 全平台建置輸出（APK / macOS zip / Linux / Windows / HTML）
├── build.sh                    # 統一測試＋建置腳本（VERSION=2.6.0，可選 APK/macOS 重打包）
└── go.mod                      # Go 1.24（零外部相依）
```

## 2. 資料流與核心契約

### 2.1 本機儲存契約（`SafeStorage` + `IndexedDB`）
| 儲存位置 | Key | 資料內容與格式 |
| :--- | :--- | :--- |
| `localStorage` | `chrono_custom_presets` | 預設樣板陣列 `[{ id, name, minutes, seconds, tag, rules: [...] }]`（每組預設各自持有獨立 `rules`） |
| `localStorage` | `chrono_active_preset_id` | 目前選中的預設 ID |
| `localStorage` | `chrono_custom_rules` | 目前作用中的規則清單快照 |
| `localStorage` | `chrono_theme` | 主題 ID（`cyber` / `aurora` / `forest` / `sunset` / `ocean` / `frost`） |
| `localStorage` | `chrono_breath_speed` | 呼吸燈速度倍率（`0` ～ `3`，預設 `1`） |
| `localStorage` | `chrono_master_volume` | 全域音量（`0` ～ `1`，預設 `1`） |
| `localStorage` | `chrono_muted` | 一鍵靜音布林值（同步關閉提示音、自定 MP3 與 TTS） |
| `localStorage` | `chrono_auto_break_enabled` | 番茄鐘自動接續休息開關（預設 `false`） |
| `localStorage` | `chrono_break_minutes` | 自動休息分鐘數（`1` ～ `60`，預設 `5`） |
| `localStorage` | `chrono_wakelock_pref` | 螢幕保持常亮布林值 |
| `localStorage` | `chrono_history` | 完成結算歷史紀錄陣列（超過 500 筆提示匯出與清除 90 天前紀錄） |
| `IndexedDB` | `ChronoGlowAudioDB` / `rule_audios` | 以 `<presetId>__<ruleId>` 為主鍵儲存 `{ ruleId, name, data: ArrayBuffer }`，各預設與各規則完全隔離 |

- `SafeStorage.set()` 具備 `QuotaExceededError` 捕捉，寫入失敗時回傳 `false` 並彈出 Toast 警示。
- 對外匯出格式：`chrono_history_YYYY-MM-DD.json`、`chrono_history_YYYY-MM-DD.csv`（UTF-8 BOM）、`chronoglow_backup_YYYY-MM-DD.json`（皆使用本機日期）。

### 2.2 本機 HTTP 啟動器契約（`127.0.0.1:8765`，埠號佔用時自動改用 `:0`）
- `GET /`（或 `/index.html`、`/ChronoGlow.html`）：注入 `<meta name="chrono-token" content="<16-byte random hex>">` 後回傳離線 HTML。
- `GET /api/ping`：回傳 `200 chronoglow`（供雙擊新執行個體偵測是否已有實例在跑）。
- `POST /api/heartbeat`（需 `X-Chrono-Token`，`subtle.ConstantTimeCompare`）：頁面每 3 秒發送一次；超過 15 秒無心跳則伺服器自動關閉。
- `POST /api/bye?token=<token>`（`pagehide` 時以 `sendBeacon` 發送）：延遲 4 秒確認無重連後自動關閉（F5 重整不會誤關）。
- `POST /api/notify`（需 `X-Chrono-Token`，`io.LimitReader` 上限 4096 bytes）：接收 `{ title, body }` 並觸發作業系統原生右下角通知（Linux `notify-send --` 防參數注入並於 goroutine 回收子行程）。

## 3. 關鍵設計模式
- **高精度防漂移計時與番茄鐘連段**：核心以 `accumulatedElapsedMs + (Date.now() - startTimestamp)` 計算時間差，`setInterval(timerTick, 100)` 僅負責刷新畫面；倒數歸零時依 `autoBreakEnabled` 決定自動結算接續休息或無縫轉為 `OVERTIME`。
- **主題與呼吸燈引擎**：透過 `data-theme` 切換 CSS 變數（`--bg-page`、`--glass-bg`、`--glow-a/b`）；呼吸燈動畫週期以 `calc(<base>s / var(--breath-speed, 1))` 動態縮放，`speed <= 0` 時加上 `.breath-off` 停用動畫。
- **Per-Preset 規則與音效隔離**：
  - `cloneRules()` 深拷貝規則陣列，`persistRulesForActivePreset()` 同步寫回目前預設的 `rules`。
  - 預設下拉與預設管理列表採用 `data-preset-id` + `data-preset-action` 事件委派（已移除 `escapeJs` 與死碼 `arrayBufferToBase64`）。
- **防自定 MP3 重疊播放**：`stopCustomAudioNow()` 確保單一 `AudioBufferSourceNode` 播放、`decodeRuleCustomAudio()` 共用解碼 Promise、`800ms` 同規則冷卻保護，且傳給 `AndroidBridge` 時將 `custom` 轉為原生 `none` 防止 `ToneGenerator` 搶聲。
