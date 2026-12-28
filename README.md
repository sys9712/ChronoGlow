# 禪悅拾光 | ChronoGlow — 跨平台智慧倒數計時器 (v2.6.0)

**禪悅拾光（ChronoGlow）** 是一款結合現代半透明毛玻璃（Glassmorphism）、動態呼吸光暈與多階段智慧提醒的跨平台離線倒數計時器。

## 核心特色
- **倒數無縫轉超時累計 & 番茄鐘連段**：倒數歸零預設進入正向超時累計（`+MM:SS`）；也可於設定開啟「專注結束自動接續休息」（預設 `5` 分鐘，可調 `1`～`60` 分鐘）。
- **全域鍵盤快捷鍵 & 分頁標題同步**：支援 `Space`（開始/暫停）、`R`（重設）、`Z`（禪意模式）、`M`（靜音切換）、`F`（完成結算）、`Esc`（關閉彈窗/退出 Zen）；分頁標題即時顯示倒數，歸零／超時時交替閃爍 `⏰ 時間到！`。
- **全域音量與一鍵靜音**：系統設定支援 `0%`～`100%` 總音量滑桿，頂部與 Zen 模式支援一鍵靜音（同步關閉提示音、自定 MP3 與語音 TTS，保留振動與通知）。
- **可調式呼吸燈頻率**：系統設定支援滑桿與快捷鈕調整呼吸燈速度（`0` 關閉 ～ `3.0x` 疾速）。
- **每組預設獨立提醒規則 & 自定 MP3**：每個預設樣板各自保存獨立的提醒規則清單；每條規則可選 16 種離線合成提示音或上傳專屬 MP3（儲存於 `IndexedDB`，依「預設 × 規則」隔離）。
- **完整備份還原、統計與 CSV 匯出**：支援設定＋預設＋規則（可選含歷史）JSON 匯出／匯入（合併或完全覆蓋）、UTF-8 BOM CSV 匯出、今日／本週專注統計，以及超過 `500` 筆主動提示清理 90 天前舊紀錄。
- **100% 離線自給建置**：離線 `tailwindcss.min.js` 已納入 `assets/vendor/`，零外部 CDN、零雲端後端。

## 各平台執行檔 (`dist/` & GitHub Releases)

| 平台 | 檔案名稱 | 版本 | 啟動方式 |
| :--- | :--- | :---: | :--- |
| **離線單一網頁** | `dist/ChronoGlow.html` | `v2.6.0` | 任一瀏覽器直接雙擊開啟 |
| **Windows (x86_64)** | `dist/chronoglow-windows-amd64.exe` | `v2.6.0` | 直接雙擊執行（無黑窗、WinRT 右下角通知） |
| **Linux (x86_64)** | `dist/chronoglow-linux-amd64` | `v2.6.0` | `chmod +x chronoglow-linux-amd64 && ./chronoglow-linux-amd64` |
| **Linux (ARM64)** | `dist/chronoglow-linux-arm64` | `v2.6.0` | `chmod +x chronoglow-linux-arm64 && ./chronoglow-linux-arm64` |
| **Android** | `dist/ChronoGlow-v2.5.0.apk` | `v2.5.0`※ | 直接安裝 APK（若裝過舊簽章版本請先解除安裝舊版） |
| **macOS** | `dist/ChronoGlow-v2.5.0-macOS.zip` | `v2.5.0`※ | 解壓後雙擊 `ChronoGlow.app`（若遇 Gatekeeper 阻擋請執行 `xattr -cr ~/Downloads/ChronoGlow.app`） |

> ※ Android APK 與 macOS `.app` 外殼需在具備 `/tmp/apk-build` 與 `/tmp/macos-build` 的環境重新打包，目前保留上一版穩定檔。

## 文件
- [完整使用手冊](docs/ChronoGlow_使用手冊.md)
- [產品與規格總表 (PRD)](docs/PRD.md)
- [系統架構現況 (ARCHITECTURE)](docs/ARCHITECTURE.md)
- [開發規範 (RULES)](docs/RULES.md)
- [決策與避坑紀錄 (DECISIONS)](docs/DECISIONS.md)
- [任務與進度交接 (TASKS)](docs/TASKS.md)
- [系統軟體規格需求書 (SRS)](docs/countdown_timer_specification.md)
