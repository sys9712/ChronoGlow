# 禪悅拾光 | ChronoGlow — 跨平台智慧倒數計時器 (v2.5.0)

**禪悅拾光（ChronoGlow）** 是一款結合現代半透明毛玻璃（Glassmorphism）、動態呼吸光暈與多階段智慧提醒的跨平台離線倒數計時器。

## 核心特色
- **倒數無縫轉超時累計**：倒數歸零後自動進入正向超時累計（`+MM:SS`），精確結算總時長。
- **可調式呼吸燈頻率**：系統設定支援滑桿與快捷鈕調整呼吸燈速度（`0` 關閉 ～ `3.0x` 疾速）。
- **每組預設獨立提醒規則**：每個預設樣板各自保存獨立的提醒規則清單，修改不互相影響；點擊「💾 存回預設」直接儲存並提示。
- **每條規則獨立自定 MP3**：每條規則可各自挑選 16 種離線合成提示音或上傳專屬 MP3（依「預設 × 規則」獨立存檔於本機）。
- **完整離線運作**：所有平台皆已內嵌 Tailwind 與音效引擎，無網路環境亦可完整使用。

## 各平台執行檔 (`dist/` & GitHub Releases)

| 平台 | 檔案名稱 | 啟動方式 |
| :--- | :--- | :--- |
| **Android** | `dist/ChronoGlow-v2.5.0.apk` | 直接安裝 APK（若裝過舊簽章版本請先解除安裝舊版） |
| **macOS** | `dist/ChronoGlow-v2.5.0-macOS.zip` | 解壓後雙擊 `ChronoGlow.app`（若遇 Gatekeeper 阻擋請執行 `xattr -cr ~/Downloads/ChronoGlow.app`） |
| **Linux (x86_64)** | `dist/chronoglow-linux-amd64` | `chmod +x chronoglow-linux-amd64 && ./chronoglow-linux-amd64` |
| **Linux (ARM64)** | `dist/chronoglow-linux-arm64` | `chmod +x chronoglow-linux-arm64 && ./chronoglow-linux-arm64` |
| **Windows (x86_64)** | `dist/chronoglow-windows-amd64.exe` | 直接雙擊執行 |
| **離線單一網頁** | `dist/ChronoGlow.html` | 任一瀏覽器直接雙擊開啟 |

## 文件
- [完整使用手冊](docs/ChronoGlow_使用手冊.md)
- [系統軟體規格需求書 (SRS)](docs/countdown_timer_specification.md)
