# PROGRESS — 開發進度追蹤

> **任何 agent（Claude Code / Codex / 人類）接手開發前，先讀這份檔案再讀 `SPEC.md`。**
> 更新規則：完成一項就打勾並簡述結果；若中途中斷，在「目前狀態」區塊寫下卡在哪、下一步是什麼。

## 目前狀態

- 日期：2026-08-11
- **Phase 1 架構閘門已通過。** 實機測試 iPad Safari、Windows 筆電 Chrome、Android
  Chrome 三個平台，畫面皆能正常顯示（過程中修正了三個 bug，見下方除錯記錄）。
- 已完成 Phase 3 的三項 UI 優化（停止廣播、操作說明頁、中英文切換）、開源授權
  （LICENSE/NOTICE.md）、多教室標籤功能。
- **Phase 2 SFU 多人扇出已實機驗證通過。** 使用者同時用 Windows 電腦、iPad、
  Android 手機三台裝置連線，老師端畫面能同時正常廣播給全部三台，多消費者
  扇出、PLI on-join、trickle ICE 皆運作正常。過程中額外修正一個 host.html
  的語法錯誤（多餘的 `});` 導致按鈕完全沒反應，已修正並用 `node --check`
  驗證三個頁面的 inline script 語法）。
- **Phase 4 打包完成。** 修正了關鍵缺陷：原本用 `http.ServeFile` 讀磁碟上的
  `web/` 資料夾，不是真正的單一執行檔（複製 .exe 給別人會壞掉）。已改用
  `//go:embed` 內嵌所有前端資源，並用「執行檔單獨放在沒有 web/ 資料夾的目錄」
  測試證實可獨立分發。已產出 `dist/` 下 Windows + macOS（Intel/Apple Silicon）
  三個執行檔與老師快速指南。**macOS 版本尚未在真實 Mac 上測試過**，這是唯一
  尚待驗證的缺口。
- 下一步：把 `dist/broadcaster-windows-amd64.exe` 交給使用者做「真正雙擊執行」
  測試（而非 `go run .`），驗證自動開瀏覽器、SmartScreen 警告、防火牆彈窗這條
  路徑；若有 Mac 可測，同步驗證 macOS 版本。之後是 Phase 5 的 20 台負載測試。
- 卡住的地方：無。

### 除錯記錄（Phase 1 過程中修正的 bug，供未來參考）

1. **Trickle ICE 缺失** — offer/answer 建立後直接送出 SDP，未交換 ICE candidate，
   WebSocket 訊令正常但 media connection 永遠連不上（症狀：學生端一直「連線中斷，
   3秒後重試」）。修正：當時的 `internal/signal/signal.go`（Phase 2 已改寫並移至
   `internal/sfu/sfu.go`）、`host.html`、`viewer.html` 三處加上
   `OnICECandidate`/`onicecandidate` 即時送出與接收。
2. **Windows 防火牆網路設定檔不符** — 防火牆規則只允許「公用網路」，但電腦網路設定檔
   是「私人網路」，規則對不上導致連線逾時。解法：在「允許應用程式通過防火牆」內為
   broadcaster.exe 額外勾選「私人」。
3. **缺少 PLI，畫面全黑** — 老師端 track 轉發沒有請求關鍵影格，瀏覽器編碼器不會主動
   送出 I-frame，學生端 decoder 沒東西可畫（連線成功但黑畫面）。修正：HostHandler
   的 OnTrack 內加上每 3 秒送一次 `rtcp.PictureLossIndication` 的 goroutine。
4. **Android Chrome 黑畫面（其他平台正常）** — `<video>` 只有 `autoplay` 沒有
   `muted`，觸動瀏覽器自動播放政策封鎖播放（行動版 Chrome 最嚴格）。修正：加上
   `muted` 屬性，並在 `ontrack` 內明確呼叫 `video.play()` 攔截失敗情形顯示於畫面。

## Phase 0 — 專案骨架（已完成）

- [x] git init
- [x] SPEC.md（技術規格與硬性約束）
- [x] CLAUDE.md（Claude Code 專案摘要）
- [x] AGENTS.md（Codex 專案摘要）
- [x] PROGRESS.md（本檔案）
- [x] go.mod + 目錄結構（main.go, internal/sfu, internal/webserver, web/）
- [x] Go 環境安裝（winget install GoLang.Go）

## Phase 1 — 風險驗證（架構閘門，優先於一切功能開發）

**目標：** 證明 iOS Safari 能在自簽憑證下播放本地 WebRTC 串流，且文字清晰可辨。這是本專案最大的不確定性，失敗的話整個架構要重新評估。

- [x] 最小 Go 程式：產生自簽憑證、啟動 HTTPS 伺服器
- [x] 最小 host.html：`getDisplayMedia` 擷取畫面、建立 PeerConnection、傳送 offer
- [x] 最小 viewer.html：接收 offer、建立 PeerConnection、顯示 video
- [x] 最小 WebSocket 信令（單一學生，不需要 SFU 扇出）
- [x] **實機測試：** 用真的 iPad Safari 連線，確認能顯示畫面
- [x] **實機測試：** 確認自簽憑證的「繼續前往」流程符合預期
- [ ] **實機測試：** 廣播含小字的畫面，確認清晰可辨（尚未專項測試，一般畫面已確認可顯示）

**驗證結果：**
- iPad Safari：PASS（自簽憑證「繼續前往」流程符合預期，畫面正常顯示）
- Windows 筆電 Chrome：PASS
- Android Chrome：PASS（過程中發現需加 `muted` 屬性才能通過自動播放政策，已修正）
- 文字清晰度專項測試：尚未做（下次廣播 Roblox Studio 實際畫面時一併確認）

## Phase 2 — SFU 核心（Phase 1 通過後才開始）

- [x] `internal/sfu/sfu.go` — 取代原本 Phase 1 的 `internal/signal`（一對一），
      Hub 改為 `map[string]*viewerConn` 登記所有學生連線
- [x] 單一上行 track 扇出至多個下行 PeerConnection（`TrackLocalStaticRTP` 本身支援
      多消費者，老師端讀取/轉發迴圈不需改動，只需對同一個 track 呼叫多次 `AddTrack`）
- [x] PLI on join：學生 ICE 連線達到 `Connected` 狀態時觸發一次 `hostPLI()`；另保留
      10 秒定期 PLI 作為封包遺失的復原手段（比 Phase 1 的 3 秒放寬，避免多學生情境
      下關鍵幀頻繁疊加吃掉頻寬）
- [x] ICEServers 留空設定（SPEC.md §2.2，沿用 Phase 1）
- [x] SDP codec 過濾，只保留 H.264（沿用 Phase 1）
- [x] 老師斷線清理：`onHostDisconnect()` 清空 track 並主動關閉所有學生連線，
      學生端既有的 3 秒自動重連機制會在老師重新開播時自動接上新 track
      （選擇「斷線讓學生重連」而非 `ReplaceTrack`，因為前者已測試過且更簡單）
- [x] `/api/stats` 回傳 `viewerCount`，host.html 每 3 秒輪詢並顯示「目前連線學生數」

**實機驗證結果：** PASS。使用者用 Windows 電腦 + iPad + Android 手機三台裝置
同時連線，老師端畫面能同時廣播給全部三台。Phase 2 核心目標（多學生扇出）
達成。20 台等級的正式負載測試與 2 小時穩定度仍屬 Phase 5 範疇，尚未執行。

## Phase 3 — 前端頁面

- [x] `web/host.html`：QR Code 產生、開始/結束廣播按鈕、教室標籤設定、說明頁連結、中英文切換
- [x] `web/viewer.html`：全螢幕 video、自動重連、連線狀態提示、教室標籤徽章、中英文切換
- [x] `contentHint = 'text'` + `degradationPreference = 'maintain-resolution'` 設定（SPEC.md §5）
- [x] `web/help.html` 操作說明頁（各瀏覽器憑證信任步驟、防火牆設定、連線疑難排解）
- [x] `web/lang.js` 極簡中英文切換（SPEC.md §5.5）
- [x] 結束廣播：按鈕與瀏覽器原生「停止分享」共用同一套清理流程，伺服器端同步清除 teacherTrack
- [ ] 學生連線清單、即時碼率顯示（Phase 2 SFU 完成後才有多學生資料可顯示，屆時一併補上）

## Phase 4 — 打包與交付

- [x] 自動開啟預設瀏覽器（Windows: `start`, macOS: `open`）（Phase 1 已完成）
- [x] `main.go` 改用 `//go:embed web` 內嵌所有前端資源，取代原本讀磁碟的
      `http.ServeFile`。**已驗證：** 把編譯好的執行檔單獨複製到沒有 `web/`
      資料夾的目錄執行，`/`、`/viewer`、`/help`、`/lang.js`、`/qrcode.png`
      皆正常回應，證明是真正可獨立分發的單一執行檔。
- [x] 跨平台編譯：`dist/broadcaster-windows-amd64.exe`、
      `dist/broadcaster-macos-arm64`（M1/M2/M3）、
      `dist/broadcaster-macos-amd64`（Intel Mac），皆加 `-ldflags "-s -w"` 縮小體積。
      Pion 為純 Go 實作無 cgo 依賴，跨平台編譯無額外問題。
      **macOS 版本僅完成編譯，尚未在真實 Mac 上實機測試**，需誠實標註此限制。
- [x] `web/help.html` 補上 Windows SmartScreen／macOS Gatekeeper 首次執行的
      處理步驟（未簽章執行檔的正常現象，非程式錯誤）
- [x] `dist/README-老師版.txt` 三行版快速指南（雙擊 → 安全性警告仍要執行 →
      防火牆允許），供不會主動點開 `/help` 的老師使用

## Phase 5 — 驗收測試

- [ ] 延遲測量 <150ms（毫秒計時器 + 雙螢幕拍照比對）
- [ ] 文字清晰度（Roblox Studio Script 畫面）
- [ ] 20 台實機負載測試，2 小時穩定度

---

## 給接手 agent 的提醒

- 所有硬性約束在 `SPEC.md` §2，違反視為缺陷，不要因為「先求能動」而妥協。
- `contentHint` 用 `'text'` 不是 `'detail'`（VP9 已知 bug，見 SPEC.md §4）。
- `ICEServers` 必須留空陣列，不要加 STUN/TURN。
- 每完成一個 checkbox 就 commit，commit message 說明對應 Phase 與項目。
- codebase-memory MCP 索引請在 Phase 1 程式碼寫出後再執行（空目錄索引無意義）。
