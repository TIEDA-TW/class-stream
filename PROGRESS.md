# PROGRESS — 開發進度追蹤

> **任何 agent（Claude Code / Codex / 人類）接手開發前，先讀這份檔案再讀 `SPEC.md`。**
> 更新規則：完成一項就打勾並簡述結果；若中途中斷，在「目前狀態」區塊寫下卡在哪、下一步是什麼。

## 目前狀態

- 日期：2026-08-11
- **Phase 1 架構閘門已通過。** 實機測試 iPad Safari、Windows 筆電 Chrome、Android
  Chrome 三個平台，畫面皆能正常顯示（過程中修正了三個 bug，見下方除錯記錄）。
- 目前系統只支援「一位老師 + 一位學生」（Hub 只存單一 teacherTrack），尚未支援多學生
  同時觀看，這是 Phase 2 的範圍。
- 下一步：先做三項 Phase 3 UI 優化（停止廣播、操作說明頁、中英文切換，見下方待辦），
  接著進入 Phase 2 SFU 多人扇出。
- 卡住的地方：無。

### 除錯記錄（Phase 1 過程中修正的 bug，供未來參考）

1. **Trickle ICE 缺失** — offer/answer 建立後直接送出 SDP，未交換 ICE candidate，
   WebSocket 訊令正常但 media connection 永遠連不上（症狀：學生端一直「連線中斷，
   3秒後重試」）。修正：`internal/signal/signal.go`、`host.html`、`viewer.html`
   三處加上 `OnICECandidate`/`onicecandidate` 即時送出與接收。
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

- [ ] `internal/sfu/sfu.go` — Pion PeerConnection 管理
- [ ] 單一上行 track 扇出至多個下行 PeerConnection
- [ ] PLI on join（新學生加入時向老師端請求關鍵影格）
- [ ] ICEServers 留空設定（SPEC.md §2.2）
- [ ] SDP codec 過濾，只保留 H.264

## Phase 3 — 前端頁面

- [x] `web/host.html`：QR Code 產生、開始/結束廣播按鈕、教室標籤設定、說明頁連結、中英文切換
- [x] `web/viewer.html`：全螢幕 video、自動重連、連線狀態提示、教室標籤徽章、中英文切換
- [x] `contentHint = 'text'` + `degradationPreference = 'maintain-resolution'` 設定（SPEC.md §5）
- [x] `web/help.html` 操作說明頁（各瀏覽器憑證信任步驟、防火牆設定、連線疑難排解）
- [x] `web/lang.js` 極簡中英文切換（SPEC.md §5.5）
- [x] 結束廣播：按鈕與瀏覽器原生「停止分享」共用同一套清理流程，伺服器端同步清除 teacherTrack
- [ ] 學生連線清單、即時碼率顯示（Phase 2 SFU 完成後才有多學生資料可顯示，屆時一併補上）

## Phase 4 — 打包與交付

- [ ] 自動開啟預設瀏覽器（Windows: `start`, macOS: `open`）
- [ ] 跨平台編譯（Windows .exe, macOS 執行檔）
- [ ] 一頁圖解操作說明（含防火牆允許提示）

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
