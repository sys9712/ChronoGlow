# TASKS.md — 禪悅拾光 | ChronoGlow 任務與進度交接

## 1. 目前穩定版本狀態
- **版本**：`v2.5.1`（Git `main` 分支 `9558d18`，所有 audit 修復已完成並驗證）
- **已完成且驗證模組**：
  - ✅ 核心計時與超時累計引擎、6 款主題、系統設定「呼吸燈頻率（`0`～`3.0x`）」
  - ✅ 預設樣板獨立規則儲存與 `💾 存回預設` 直接儲存提示
  - ✅ 每條規則獨立自定 MP3（`IndexedDB` 依 `<presetId>__<ruleId>` 隔離儲存）＋防重複播放
  - ✅ Windows GUI 無黑窗執行檔（`-H=windowsgui`＋專屬圖示＋WinRT 右下角系統通知＋Heartbeat 自動結束）
  - ✅ 全平台編譯與驗證通過（`./build.sh`：`verify_frontend.mjs` + `go test ./cmd/chronoglow/...`）
  - ✅ 同步發佈至 Private GitHub (`sys9712/ChronoGlow`) 與 Google Drive `到數計時器/`

## 2. 待辦清單（Next Steps，依優先順序）
1. **P1 — 實機端到端驗收**：
   - 在 Windows 11 實機驗證新版 `chronoglow-windows-amd64.exe`（確認 `X-Chrono-Token` 保護下 WinRT 右下角通知正常彈出、關閉視窗後可直接刪除 `.exe`）。
   - 在 Android 實機驗證新版 `ChronoGlow-v2.5.0.apk`（解除安裝舊簽章版本後安裝，確認預設獨立規則與自定 MP3 正常運作）。
   - 在 macOS 實機驗證 `ChronoGlow-v2.5.0-macOS.zip`（搭配 `xattr -cr`）。
2. **P2 — 前端模組化拆分（僅在需要新增大型功能時進行）**：
   - 目前 `src/index.html` 為 4,127 行單檔；若後續要大幅擴充功能，可依職責拆為 `storage.js`、`audio.js`、`timer.js`、`ui.js` 並由 `build.sh` 內嵌合併為單一離線 HTML。
3. **P3 — 精簡 Git 追蹤產物**：
   - 若不需直接在 Git repo 內保存編譯檔，可將 `dist/` 與自動產生的嵌入複本（`cmd/chronoglow/ChronoGlow.html`、`cmd/chronoglow/icon.png`）移至 `.gitignore`，改由 GitHub Releases 託管二進位檔案。

## 3. 已知小問題（Known Issues）
- **原生外殼原始碼未納入 Repo**：Android `classes.dex`（`TimerForegroundService` / `AndroidBridge`）與 macOS `ChronoGlow.app/Contents/MacOS/ChronoGlow` 為預編譯二進位，目前由 `build.sh` 直接替換其內部網頁與圖示資源後重打包，尚無法從本 repo 重新編譯原生 Java/Swift 外殼。
- **無瀏覽器 E2E 自動化測試**：目前自動化測試涵蓋 Go 後端安全／路由單元測試與前端靜態語法／不變量檢查，尚未加入 Playwright 等真實瀏覽器互動測試。
- **極端大量歷史紀錄**：若長期累積數千筆含完整 `logs` 的歷史紀錄，仍可能接近 `localStorage` 5MB 上限（目前已有 `SafeStorage.set` 滿載提示與 JSON 匯出／清空機制）。
