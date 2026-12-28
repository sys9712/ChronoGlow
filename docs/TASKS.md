# TASKS.md — 禪悅拾光 | ChronoGlow 任務與進度交接

## 1. 目前穩定版本狀態
- **版本**：`v2.6.0`（Phase 1 修復與清理 + Phase 2 體驗升級 + Phase 3 資料工具全數完成）
- **已完成且驗證模組**：
  - ✅ 核心計時與超時累計引擎、6 款主題、呼吸燈頻率（`0`～`3.0x`）、番茄鐘自動接續休息模式
  - ✅ 全域鍵盤快捷鍵（`Space`/`R`/`Z`/`M`/`F`/`Esc`）、分頁標題同步倒數與歸零閃爍
  - ✅ 全域音量滑桿（`0%`～`100%`）與一鍵靜音（同步靜音提示音、自定 MP3 與 TTS）
  - ✅ 預設樣板獨立規則儲存、事件委派安全重構（移除 `escapeJs` 與死碼 `arrayBufferToBase64`）
  - ✅ 完整備份 JSON 匯出／匯入（合併／覆蓋、可選歷史紀錄）、UTF-8 BOM CSV 匯出、今日／本週統計、超過 500 筆提醒與清除 90 天前紀錄
  - ✅ Go 啟動器安全與穩健性強化（`ConstantTimeCompare`、`notify-send --` + 子行程回收、`LOCALAPPDATA` 空值防護）
  - ✅ `assets/vendor/tailwindcss.min.js` 離線內嵌自給建置（`build.sh` 不再依賴 `/tmp/tailwindcss.min.js`）

## 2. 待辦清單（Next Steps，依優先順序）
1. **P1 — 實機端到端驗收**：
   - 在 Windows 11 實機驗證新版 `chronoglow-windows-amd64.exe`（WinRT 右下角通知、關閉視窗自動釋放 `.exe`）。
   - 在瀏覽器／桌面版驗證 `v2.6.0` 快捷鍵、全域靜音、番茄鐘自動接續休息與 JSON 備份還原。
   - 如需更新 Android APK / macOS `.app` 內嵌網頁，補齊 `/tmp/apk-build` / `/tmp/macos-build` 後重跑 `./build.sh`。
2. **P2 — 前端模組化拆分（僅在需要新增大型功能時進行）**：
   - 可依職責拆為 `storage.js`、`audio.js`、`timer.js`、`ui.js` 並由 `build.sh` 內嵌合併為單一離線 HTML。
3. **P3 — 精簡 Git 追蹤產物（暫緩）**：
   - 目前維持追蹤 `dist/` 與嵌入複本；後續如需瘦身可移至 `.gitignore` 改由 GitHub Releases 託管。

## 3. 已知小問題（Known Issues）
- **原生外殼原始碼未納入 Repo**：Android `classes.dex`（`TimerForegroundService` / `AndroidBridge`）與 macOS `ChronoGlow.app/Contents/MacOS/ChronoGlow` 為預編譯二進位，目前由 `build.sh` 在 `/tmp/apk-build` 與 `/tmp/macos-build` 存在時重新打包。
- **無瀏覽器 E2E 自動化測試**：目前自動化測試涵蓋 Go 後端安全／路由單元測試與前端靜態語法／不變量檢查，尚未加入 Playwright 等真實瀏覽器互動測試。
