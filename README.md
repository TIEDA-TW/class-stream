# 3D Code-Broadcaster

**兒童程式教室無線畫面廣播系統** — 老師端一鍵廣播 Roblox Studio / Minecraft Education 畫面，最多 20+ 台學生 BYOD 設備即時觀看，純區域網路運作、零安裝、零終端機操作。

[English README](README.en.md)

---

## 這是什麼

程式教室裡，老師需要把螢幕（Roblox Studio、Minecraft Education 等含有小字程式碼與 3D 動態畫面）即時投給每個學生自己的裝置（iPad、Android 手機、筆電，品牌型號不一）看。本專案用瀏覽器原生 WebRTC 做到：

- **老師端**：雙擊執行檔即開始，瀏覽器分享螢幕即可廣播，不需安裝任何 App。
- **學生端**：掃 QR Code 或輸入網址，純網頁播放，不需安裝 App、外掛或憑證。
- **不經過網際網路**：所有畫面資料只在教室區域網路內傳輸，老師電腦本身就是伺服器。

## 特色

- ⚡ **低延遲**：WebRTC 直連，目標 100–150ms 端到端延遲
- 👥 **多人同看**：內建 SFU（Selective Forwarding Unit），單一上行畫面同時扇出給任意數量學生
- 🔒 **純區網、零外連**：`ICEServers` 留空，不依賴 STUN/TURN，不接觸網際網路
- 📱 **跨裝置零安裝**：iOS Safari、Android Chrome、桌面瀏覽器皆可直接觀看
- 🔤 **文字清晰**：`contentHint='text'` + H.264 編碼 + 維持解析度優先策略，程式碼小字清晰可辨
- 📦 **單一執行檔**：Go `embed` 內嵌所有前端資源，跨平台編譯（Windows / macOS Intel / macOS Apple Silicon）
- 🌐 **中英雙語介面**：一鍵切換，無建置流程

## 系統需求

- **老師端**：Windows 10+ 或 macOS，瀏覽器需為 **Chrome 或 Edge**（螢幕擷取 API 限制，桌面版 Safari 不支援）
- **學生端**：任何支援 WebRTC 的現代瀏覽器（iOS Safari、Android Chrome、桌面瀏覽器皆可）
- **網路**：老師與學生設備需在同一區域網路（同路由器 / 同網段）

## 快速開始

### 直接使用（推薦給老師）

1. 從 [Releases](../../releases) 下載對應系統的執行檔（Windows `.exe` 或 macOS 版本）
2. 雙擊執行，會自動開啟瀏覽器並顯示教師頁
3. 點擊「開始廣播」，選擇要分享的視窗
4. 讓學生掃描頁面上的 QR Code 或輸入顯示的網址即可觀看

首次執行可能遇到 Windows SmartScreen、macOS Gatekeeper 或瀏覽器「不安全連線」提示，這些都是正常現象（未付費簽章的執行檔 + 自簽憑證），詳見系統內建的 **[使用說明頁](web/help.html)**（執行後點頁面上的「使用說明」連結）。

### 從原始碼執行（開發者）

需要 [Go 1.21+](https://go.dev/dl/)。

```bash
git clone https://github.com/TIEDA-TW/class-stream.git
cd class-stream
go run .
```

### 編譯執行檔

```bash
# Windows
go build -ldflags "-s -w" -o dist/broadcaster-windows-amd64.exe .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o dist/broadcaster-macos-arm64 .

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o dist/broadcaster-macos-amd64 .
```

Pion（Go 原生 WebRTC 實作）無 cgo 依賴，跨平台編譯不需額外工具鏈。

## 架構

```
老師 Chrome/Edge (getDisplayMedia, 硬體 H.264 編碼)
        │ WebRTC 上行 (1 條, ~2Mbps)
        ▼
Go 單一執行檔 (本地執行, 非雲端)
  ├─ HTTPS 靜態網頁伺服器 (go:embed 內嵌 host.html / viewer.html)
  ├─ WebSocket 信令 (offer/answer/ICE exchange)
  ├─ Pion SFU (單一上行 track 扇出至多個下行)
  ├─ 自簽憑證自動產生 (首次啟動)
  └─ 自動開啟預設瀏覽器 → 教師頁
        │ WebRTC 下行 (最多 20+ 條, 各 ~2Mbps)
        ▼
學生瀏覽器 × 20+ (iOS Safari / Android Chrome / 桌面瀏覽器)
```

## 目錄結構

```
/main.go                  程式進入點：啟動 HTTPS 伺服器、產生憑證、開啟瀏覽器、路由註冊
/internal/certgen/        自簽憑證產生
/internal/sfu/sfu.go      Pion SFU Hub：PeerConnection 管理、多學生扇出、PLI 處理、WebSocket 信令
/web/host.html            教師頁：QR Code、開始/結束廣播、教室標籤、連線學生數
/web/viewer.html          學生頁：全螢幕 video、自動重連、教室標籤徽章
/web/help.html            操作說明頁
/web/lang.js              中英文切換字典
/SPEC.md                  技術規格與硬性約束（開發真理來源）
/PROGRESS.md              開發進度追蹤
```

## 為什麼是 WebRTC，不是其他方案

| 決策 | 理由 |
|---|---|
| WebRTC，非 WebSocket+JSMPEG | JSMPEG(MPEG1) 在頻寬限制內無法呈現可辨識的 1080p 程式碼文字；多台裝置軟解會讓平板過熱掉幀 |
| 自建 Go+Pion SFU，非 MediaMTX | 需要對碼率、關鍵影格、`degradationPreference` 有完全控制權，達成文字清晰度目標 |
| 瀏覽器 `getDisplayMedia`，非原生擷取程式 | 免寫多套 OS 權限程式碼；瀏覽器本身呼叫硬體編碼器，無畫質損失 |
| H.264，非 VP8/VP9 | iOS Safari 對 H.264 有硬體解碼；VP9 + `contentHint='detail'` 有已知 bug 會鎖 5fps |
| 自簽憑證，非公開 CA | `getDisplayMedia` 需要 secure context；純區網離線運作前提下，公開 CA 需要網際網路域名驗證，不可行 |

完整技術決策脈絡、硬性約束與驗收標準見 [SPEC.md](SPEC.md)。

## 隱私與資料流

- 畫面資料路徑：老師筆電 → 教室 Wi-Fi 路由器 → 學生設備，**不經過任何網際網路節點**
- 媒體傳輸強制 DTLS-SRTP 加密（WebRTC 規範強制、不可關閉）
- `ICEServers` 留空，沒有任何連線會嘗試連到教室網路以外的伺服器
- 不傳輸聲音，僅傳輸畫面

## 已知限制

- 學生端首次連線會看到瀏覽器「不安全連線」警告（自簽憑證所致），需手動點擊「繼續前往」，之後同裝置不再出現
- 若多間教室共用同一台實體 Wi-Fi AP，頻寬會疊加，建議每間教室各自獨立 AP
- macOS 版本目前僅完成交叉編譯驗證，尚待更多真實 Mac 裝置實測回饋

## 授權

本專案採 [MIT License](LICENSE) 開源釋出，歡迎自由使用、修改、散布（含商業用途），僅需保留原始著作權聲明。詳見 [NOTICE.md](NOTICE.md)。

## 致謝

由 **台灣資訊教育發展協會** 開發，開發過程使用 [Claude Code](https://claude.com/claude-code)（Anthropic）輔助。
