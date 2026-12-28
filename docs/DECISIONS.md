# DECISIONS.md — 禪悅拾光 | ChronoGlow 決策與避坑紀錄

> 紀錄已驗證的架構取捨與踩坑解法，避免新對話重複試錯。

## 1. 已放棄的方案與原因
| 項目 | 曾採方案 | 放棄原因 | 最終定案 |
| :--- | :--- | :--- | :--- |
| **Tailwind 樣式載入** | `<script src="https://www.gstatic.com/.../tailwindcss.min.js">` | 離線環境或外部網路受限時會跑版 | 建置時由 `build.sh` 直接內嵌離線版 `tailwindcss.min.js` |
| **提示音設定位置** | 系統設定放全域「自定 MP3」與「內建提示音庫」 | 多條規則無法各自搭配不同 MP3，系統設定過於冗長 | 系統設定只保留「防驚嚇漸強」，選音與上傳 MP3 全部下放至各規則編輯視窗 |
| **自定 MP3 持久化** | Base64 存入 `localStorage`（`chrono_rule_audio_*`） | 2~3 個 MP3 即撞破 5MB 上限，導致歷史紀錄與規則寫入靜默失敗 | 專存 `IndexedDB`（`ChronoGlowAudioDB`），啟動時自動遷移並清除舊版 `localStorage` MP3 |
| **Windows 視窗生命週期** | 以 `cmd.Wait()` 等待 Edge/Chrome 啟動行程結束 | Windows Chromium 啟動 stub 喚起視窗後立刻退出，導致伺服器提早關閉出現 `127.0.0.1 拒絕連線`，或殘留程序鎖死 `.exe` | 改用頁面 `heartbeat`（3s）＋ `pagehide` `/api/bye`（4s 寬限），關閉視窗自動結束並釋放 `.exe` |
| **Windows 系統通知** | 瀏覽器 `Notification` API / Win32 `Shell_NotifyIconW` 氣泡 | `--app` 模式靜默略過通知權限詢問；Win11 常略過傳統氣泡 | 後端 `/api/notify` 呼叫 WinRT `ToastNotificationManager`（PowerShell `-EncodedCommand`），失敗時降級回氣泡 |
| **Python 啟動器** | `run_chronoglow.py` | 根目錄已無 `ChronoGlow.html`，執行直接 404，且功能與 Go 執行檔重複 | 刪除 `run_chronoglow.py`，統一使用 `dist/` 執行檔或雙擊 `dist/ChronoGlow.html` |

## 2. 踩過的坑與解法
1. **macOS Gatekeeper「已損毀，無法打開」**
   - **原因**：從 Google Drive 下載未經 Apple 公證的 `.app`，會被加上 `com.apple.quarantine` 隔離標記；且在 Linux 上修改壓縮包內的 HTML 若保留舊 `_CodeSignature` 會導致簽章破損。
   - **解法**：`build.sh` 打包 macOS 時移除無效 `_CodeSignature`；使用者下載解壓後執行 `xattr -cr ~/Downloads/ChronoGlow.app` 清除隔離標記即可。
2. **自定 MP3 差 0.5 秒重複／回音播放**
   - **原因**：非同步 `decodeAudioData` 未去重、連續觸發未停掉前一個 `AudioBufferSourceNode`，以及 Android `TimerForegroundService` 看到 `sound: "custom"` 時額外用 `ToneGenerator` 發聲。
   - **解法**：`stopCustomAudioNow()` 單一音源鎖定 + `decodeRuleCustomAudio()` Promise 去重 + `800ms` 冷卻 + `AndroidBridge` 快照將 `custom` 轉為 `none`。
3. **修改一條規則導致所有預設樣板一起變動**
   - **原因**：早期所有預設共用單一全域 `chrono_custom_rules`，且 MP3 只以 `ruleId` 為 key。
   - **解法**：每個預設物件各自持有深拷貝的 `rules` 陣列，MP3 以 `<presetId>__<ruleId>` 雙重隔離儲存。
4. **Linux 跨平台編譯 Windows `.syso` 圖示資源失敗**
   - **原因**：僅安裝 `binutils-mingw-w64-x86-64` 時缺少 `x86_64-w64-mingw32-gcc` 前處理器。
   - **解法**：執行 `x86_64-w64-mingw32-windres --preprocessor=cat ...` 即可順利產出 `.syso`。
5. **Windows PowerShell Toast 安全與卡死防護**
   - **解法**：對 `title`/`body` 過濾 `\r`/`\n` 防止跳脫 `@' ... '@` here-string，並用 `exec.CommandContext` 限制 8 秒逾時。
6. **Android APK 重新打包規範**
   - **規範**：`resources.arsc` 必須以 `ZIP_STORED`（不壓縮）寫入，再經 `zipalign -p 4` 與 `apksigner` 簽章；若與舊版簽章不同，手機需先解除安裝舊版。
7. **離線 Tailwind 來源不再依賴 `/tmp`**
   - **原因**：VM 或容器清空 `/tmp` 後，`build.sh` 讀取 `/tmp/tailwindcss.min.js` 會直接中斷；`zipalign`/`apksigner` 也會在缺少 APK 解包目錄時失敗。
   - **解法**：將離線 `tailwindcss.min.js` 納入 repo（`assets/vendor/tailwindcss.min.js`），並在 `build.sh` 對 APK/macOS 重打包加上存在性判斷。

## 3. 確定不做（Out of Scope）
- 不加入雲端同步、會員登入、後端資料庫或多人協作功能。
- 不導入 React/Vue/Webpack/Vite 等大型前端建置框架，維持單一 HTML 零依賴架構。
- 暫不導入多國語系 i18n 框架（產品介面鎖定繁體中文＋英文品牌副標）。
