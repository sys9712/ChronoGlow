# 跨平台自定義倒數計時器 — 系統軟體規格需求書 (SRS)

## 1. 專案概述 (Project Overview)

本專案旨在打造一款美觀、直覺且高度靈活的**跨平台倒數計時工具**。除了常規倒數計時外，系統具備**超時累計機制**、**多階段定時提示音與自訂振動**、**重點時段半透明呼吸燈特效**、**完整生命週期執行日誌**以及**歷史記錄管理**功能。

### 1.1 核心目標
- **多端跨平台適配**：支援 Web 瀏覽器、PWA（可安裝於桌面/手機）、並可平滑封裝為 iOS / Android 原生 App。
- **高自由度提醒**：支援自定 MP3 上傳、預設經典鈴聲、自定振動節奏與可選 TTS 語音朗讀。
- **超時無縫接軌**：倒數結束未手動停止時自動轉入超時累計，精確結算總時長。
- **沉浸視覺反饋**：採用現代半透明毛玻璃（Glassmorphism）與呼吸燈動態光暈，在關鍵時刻提供直覺的視覺張力。
- **透明化過程日誌**：記錄每一次計時的啟動、中間提醒、結束與超時事件流。

---

## 2. 視覺風格與特效設計規範 (UI/UX & Effects)

```
+-------------------------------------------------------------------+
|                        [ 禪意全螢幕按鈕 ]  [ 預設模板選單 ]        |
|                                                                   |
|         +-----------------------------------------------+         |
|         |           開始時間: 14:00:00                 |         |
|         |           預計結束: 14:25:00                 |         |
|         |           實際狀態: 超時累計 (+02:15)        |         |
|         +-----------------------------------------------+         |
|                                                                   |
|                     . - ~ ~ ~ - .                                 |
|                 . '               ' .     <<< 環狀呼吸光暈         |
|               /      +02:15.80        \       (超時琥珀紅光 /     |
|              |   (原設定: 25:00)       |       關鍵時刻金黃光)    |
|               \      [暫停] [停止]    /                           |
|                 . '               ' .     <<< 半透明毛玻璃卡片     |
|                     ' - ~ ~ ~ - '                                 |
|                                                                   |
|     [ 執行事件時間軸 (即時) ]            [ 歷史記錄 (編輯/刪除) ]      |
+-------------------------------------------------------------------+
```

### 2.1 半透明毛玻璃特效 (Glassmorphism)
- **視覺基調**：支援深色模式（Dark Mode，預設推薦，光暈效果最佳）與淺色模式（Light Mode）。
- **材質質感**：
  - 卡片容器採用 `backdrop-filter: blur(16px)` 與半透明背景色（如 `rgba(255, 255, 255, 0.08)`）。
  - 微光外邊框 `1px solid rgba(255, 255, 255, 0.15)`，增強精緻懸浮立體感。

### 2.2 重點時段呼吸燈特效 (Breathing Glow Effect)
系統依據計時狀態動態調整環狀進度條與背景光暈的顏色與頻率：

| 計時階段 | 呼吸燈顏色 | 呼吸頻率 (週期) | 視覺呈現與反饋 |
| :--- | :--- | :--- | :--- |
| **常態計時** | 霓虹青藍 (`#06b6d4` ~ `#3b82f6`) | 慢速呼吸（4.0 秒） | 溫和律動，專注不干擾工作或讀書 |
| **關鍵提醒點 (如剩餘 5 分/1 分)** | 琥珀金黃 (`#f59e0b` ~ `#eab308`) | 中速呼吸（1.5 秒） | 光暈外擴，提示使用者即將收尾 |
| **最後 10 秒倒數衝刺** | 亮珊瑚紅 (`#f43f5e`) | 快速脈衝（1.0 秒同步秒針跳動） | 視覺張力加強，搭配滴答/提示音 |
| **超時累計 (Overtime)** | 警示緋紅 (`#ef4444`) | 強烈漸變呼吸（2.0 秒） | 數字轉為紅色 `+HH:MM:SS`，背景邊緣微滲紅光 |
| **提醒觸發瞬間 (Alert Trigger)** | 珍珠白光波紋 (`#ffffff`) | 瞬態 300ms 擴散 | 提示音響起的同時，卡片向外泛起一圈半透明光暈水波紋 |

---

## 3. 核心功能規格詳細說明 (Functional Requirements)

### 3.1 計時核心、超時與結算狀態邏輯 (Timer Engine, Overtime & Finished State)
1. **高精度校時防休眠**：
   - 核心不以 `setInterval` 累積次數，改用系統時間戳物理差值 `Δt = Date.now() - startTime`。
   - 結合 **Screen Wake Lock API**，計時期間可勾選「保持螢幕常亮」，防止手機/平板休眠中斷。
2. **超時不中斷 (Continuous Overtime)**：
   - 倒數歸零時播放結束提示音，若使用者未按下【停止】，計時器自動轉為「正向累計」。
   - UI 即時顯示超時時長 `+00:03:15`。
3. **完成結算與狀態失效規範 (Finished Lifecycle & Button Deactivation)**：
   - **直接寫入歷史**：使用者點擊【完成並結算】後，無阻塞式 `alert()` 彈窗，系統直接寫入歷史記錄並在右上角彈出優雅非阻斷 Toast 通知。
   - **按鈕失效防呆**：當次行程正式宣告結束，【完成並結算】按鈕立即變更為 `disabled`（標註「已結算完成」），避免重複觸發。
   - **面板狀態保留**：介面完整保留「開始時間」、「預計結束時間」、「實際結束時間」與「總執行時長」，光暈轉為翡翠綠完成狀態，直到使用者手動重設或點擊「開始新計時」。
4. **時間統計呈現**：
   - 頁面顯眼區塊即時列出：
     - **開始時間**：`YYYY-MM-DD HH:mm:ss`
     - **預計結束時間**：`YYYY-MM-DD HH:mm:ss`
     - **實際結束時間**：按下完成按鈕時固定記錄
     - **統計總時長**：原預定時長 + 超時時長（精確到秒或毫秒）

### 3.2 自訂預設樣板管理 (Editable Presets Manager)
- 頂部導航列動態載入預設樣板清單，使用者可點擊一鍵套用。
- 支援使用者**自訂與編輯預設集**（名稱、分鐘、秒數、標籤）：
  - 具備【➕ 新增樣板】與【✏️ 編輯現有樣板】功能視窗。
  - 支援單筆刪除與【恢復原廠預設】。
  - 所有預設樣板自動持久化存入 `localStorage` (`chrono_custom_presets`)。

### 3.3 彈性多階段提醒引擎 (Multi-stage Alert Engine)
使用者可為一個計時器綁定多組自訂提醒規則：

```mermaid
flowchart LR
    Start([啟動計時]) --> Running[倒數計時中]
    Running -->|每 N 分鐘 / 倒數剩餘 N 分| MidAlert[觸發中途提示音 + 呼吸燈閃爍]
    MidAlert --> Running
    Running -->|倒數歸零 00:00| EndAlert[觸發結束提示音 + 切換超時模式]
    EndAlert --> Overtime[超時累計中]
    Overtime -->|超時每 N 分鐘| OTAlert[觸發超時警報 + 強烈呼吸燈]
    OTAlert --> Overtime
    Overtime -->|使用者手動停止| Done([結算總時長與產生日誌])
    Running -->|使用者手動停止| Done
```

1. **啟動提示 (Start Alert)**：按下啟動時計發（可選自定音效／振動／靜音）。
2. **結束提示 (Finish Alert)**：倒數歸零時計發。
3. **間隔提示 (Periodic Alert)**：
   - 設定每隔 $N$ 分鐘觸發一次。
   - **啟動時機選項**：
     - A. 從啟動開始計（例如每 10 分鐘提醒一次進度）。
     - B. 倒數剩餘 $M$ 分鐘內才開始循環（例如剩 10 分鐘後，每 2 分鐘提醒一次）。
     - C. 超時後才開始循環（例如超時後每 1 分鐘嗶一次，直到手動關閉）。
4. **特定節點提示 (Milestone Alert)**：指定倒數剩餘特定時間點（如「剩餘 15 分鐘」、「剩餘 5 分鐘」）觸發單次提醒。

### 3.4 音效與振動規格 (Audio & Vibration System)
1. **音效來源**：
   - **自定上傳**：支援使用者上傳本地 MP3 / WAV 檔案，透過瀏覽器 **IndexedDB** 儲存二進位資料（關閉網頁不遺失）。
   - **內建經典預設音**：
     - 01_清新鈴聲 (Bell)
     - 02_木魚禪音 (Temple Woodblock)
     - 03_電子嗶嗶聲 (Digital Beep)
     - 04_深沉鑼聲 (Gong)
     - 05_活力短號 (Horn)
   - **語音播報 (TTS, Text-to-Speech)**：支援啟用瀏覽器 Web Speech API 朗讀（例：「剩餘 5 分鐘」、「已超時 2 分鐘」）。
   - **聲音漸強 (Fade-in)**：可勾選 3 秒漸強，避免耳機環境下突發驚嚇。
2. **自定振動節奏 (Vibration Patterns)**：
   - 支援 Web Vibration API (`navigator.vibrate`)。
   - 預設模式：輕快單震 (`[200]`)、雙擊震動 (`[150, 100, 150]`)、急促警報 (`[300, 100, 300, 100, 500]`)。
   - 支援進階自訂逗號分隔字串（例如 `200, 100, 400` 即震 200ms、停 100ms、震 400ms）。

### 3.5 執行記錄 (Execution Timeline Log)
流程跑完（按下停止）後，系統自動在頁面上生成該次計時的完整事件追蹤：

- **日誌節點範例**：
  - `[10:00:00]` **計時啟動** — 設定目標：25 分鐘，啟用螢幕常亮。
  - `[10:10:00]` **間隔提醒 #1** — 倒數剩餘 15:00，播放《清新鈴聲》，觸發雙擊震動。
  - `[10:20:00]` **間隔提醒 #2** — 倒數剩餘 05:00，播放《清新鈴聲》，金黃呼吸燈啟動。
  - `[10:25:00]` **倒數結束** — 目標時長達成，播放《深沉鑼聲》，無縫轉入超時累計。
  - `[10:26:00]` **超時警報** — 超時 +01:00，播放短嗶聲。
  - `[10:27:42]` **手動終止** — 使用者點擊停止。
  - **總結摘要**：原定 25:00，超時 02:42，總計時長 27:42。

### 3.6 歷史記錄管理 (History Management)
1. **列表卡片顯示**：每次計時完成後自動寫入歷史記錄。
2. **欄位資訊**：日期時間、開始/結束時間、設定時長、超時時長、總時長、分類標籤、自訂備註。
3. **操作功能**：
   - **查看執行日誌**：點擊展開該次計時的完整時間軸日誌。
   - **編輯備註與標籤**：可自訂標籤（例如：#工作、#會議、#健身、#烹飪）與備註摘要。
   - **單筆刪除 / 批次選取刪除 / 全部清空**。
   - **匯出 / 匯入**：支援一鍵匯出為 JSON 或 CSV 檔案，便於資料留存與外部統計。

---

## 4. 資料模型設計 (Data Schema)

```typescript
// 1. 提醒規則設定
export interface AlertRule {
  id: string;
  name: string;
  triggerType: 'start' | 'finish' | 'interval' | 'milestone' | 'overtime_interval';
  intervalMinutes?: number;       // 每 N 分鐘觸發
  startOffsetMinutes?: number;    // N 分後才開始 / 剩餘 N 分開始
  soundType: 'preset' | 'custom' | 'tts' | 'none';
  soundSource?: string;           // 預設音 key 或自訂音效 IndexedDB 識別碼
  ttsText?: string;               // 語音報時文字範本
  vibrationPattern?: number[];    // 震動節奏數組，例如 [200, 100, 200]
  enableBreathingPulse: boolean;  // 觸發時是否伴隨光暈脈衝
}

// 2. 計時器執行設定
export interface TimerConfig {
  title: string;
  tag: string;
  targetDurationSeconds: number;  // 預設倒數秒數
  keepScreenAwake: boolean;       // 螢幕保持常亮
  alertRules: AlertRule[];        // 多組提醒規則清單
}

// 3. 單次執行事件記錄
export interface ExecutionLogEvent {
  timestamp: string;             // ISO 時間或格式化時間 HH:mm:ss
  elapsedSeconds: number;        // 當前累計秒數
  eventType: 'START' | 'PAUSE' | 'RESUME' | 'ALERT_TRIGGERED' | 'COUNTDOWN_FINISH' | 'OVERTIME_TICK' | 'STOP';
  message: string;               // 事件詳細描述
  details?: Record<string, any>;
}

// 4. 歷史持久化記錄
export interface HistoryRecord {
  id: string;
  title: string;
  tag: string;
  note: string;
  startTime: string;             // 實際開始時間
  plannedEndTime: string;        // 預計結束時間
  actualEndTime: string;         // 實際結束時間
  targetSeconds: number;         // 預定秒數
  overtimeSeconds: number;       // 超時秒數
  totalSeconds: number;          // 總執行秒數
  executionLogs: ExecutionLogEvent[]; // 該次運行的詳細日誌
  createdAt: number;
}
```

---

## 5. 技術選型與跨平台部署策略

| 平台 | 建議技術方案 | 關鍵特性與適配重點 |
| :--- | :--- | :--- |
| **核心架構** | Vue 3 + Tailwind CSS + Lucide Icons | 響應式佈局、輕量極速、半透明 Glassmorphism 與 CSS 動畫最容易調控 |
| **音訊引擎** | Web Audio API + HTML5 Audio Element | 支援音訊解碼、音量淡入漸強（GainNode）、多聲道混音 |
| **資料儲存** | LocalStorage + IndexedDB (idb-keyval) | 歷史記錄存 LocalStorage，自訂 MP3 音訊檔 Blob 存 IndexedDB |
| **螢幕防休眠** | Screen Wake Lock API (`navigator.wakeLock`) | 在計時運行時自動請求常亮，計時結束自動釋放鎖 |
| **PWA (漸進式網頁)** | Vite PWA Plugin + Web App Manifest | 支援離線快取，可直接「加到主畫面」如 App 般無網址列全螢幕使用 |
| **行動原生 App** | Capacitor (可後續平滑升級) | 一鍵將 Web 封裝為 Android APK 與 iOS IPA，提供原生震動與常駐通知保活 |

---

## 6. 開發與交付里程碑 (Milestones)

1. **階段一 (Phase 1) — 互動原型打造 (立即執行)**：
   - 完成單頁應用原型（含半透明磨砂質感、環狀呼吸燈特效）。
   - 實現倒數轉超時無縫計時、總時長精確結算。
   - 實現多組定時/間隔提示音設定、MP3 自訂上傳試聽、自訂振動測試。
   - 實現執行記錄時間軸與歷史記錄增刪改、匯出功能。
2. **階段二 (Phase 2) — 預設集與使用者體驗深化**：
   - 常用計時配置模板保存（番茄鐘、運動 HIIT、會議計時）。
   - 全螢幕極簡禪意模式（Zen Mode）。
3. **階段三 (Phase 3) — 跨平台 PWA / 行動端封裝**：
   - 離線 Service Worker 快取與 PWA 安裝支援。
   - Capacitor 原生打包驗證。
