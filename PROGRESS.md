# PROGRESS — 開發進度追蹤

> **任何 agent（Claude Code / Codex / 人類）接手開發前，先讀這份檔案再讀 `SPEC.md`。**
> 更新規則：完成一項就打勾並簡述結果；若中途中斷，在「目前狀態」區塊寫下卡在哪、下一步是什麼。

## 目前狀態

- 日期：2026-08-11
- 剛完成：專案骨架建立（SPEC.md / CLAUDE.md / AGENTS.md / PROGRESS.md / go.mod / 目錄結構）、Go 1.26.5 已透過 winget 安裝完成。
- 下一步：實作第一階段風險驗證程式（見下方 Phase 1），需要使用者以實體 iPad 測試自簽憑證下 Safari 是否能播放 WebRTC。
- 卡住的地方：無。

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

- [ ] 最小 Go 程式：產生自簽憑證、啟動 HTTPS 伺服器
- [ ] 最小 host.html：`getDisplayMedia` 擷取畫面、建立 PeerConnection、傳送 offer
- [ ] 最小 viewer.html：接收 offer、建立 PeerConnection、顯示 video
- [ ] 最小 WebSocket 信令（單一學生，不需要 SFU 扇出）
- [ ] **實機測試：** 用真的 iPad Safari 連線，確認能顯示畫面
- [ ] **實機測試：** 確認自簽憑證的「繼續前往」流程符合預期
- [ ] **實機測試：** 廣播含小字的畫面，確認清晰可辨

**驗證結果：**（測試後填寫）

## Phase 2 — SFU 核心（Phase 1 通過後才開始）

- [ ] `internal/sfu/sfu.go` — Pion PeerConnection 管理
- [ ] 單一上行 track 扇出至多個下行 PeerConnection
- [ ] PLI on join（新學生加入時向老師端請求關鍵影格）
- [ ] ICEServers 留空設定（SPEC.md §2.2）
- [ ] SDP codec 過濾，只保留 H.264

## Phase 3 — 前端頁面

- [ ] `web/host.html` 完整版：QR Code 產生、開始廣播按鈕、學生連線清單、即時碼率顯示
- [ ] `web/viewer.html` 完整版：全螢幕 video、自動重連、連線狀態提示
- [ ] `contentHint = 'text'` + `degradationPreference = 'maintain-resolution'` 設定（SPEC.md §5）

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
