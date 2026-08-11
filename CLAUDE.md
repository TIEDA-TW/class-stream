# CLAUDE.md

本專案：**3D Code-Broadcaster** — 兒童程式教室無線畫面廣播系統（老師端廣播 Roblox Studio / Minecraft Education 畫面給 20+ 台學生 BYOD 設備，純區域網路、WebRTC、零安裝）。

## 開發前必讀（依序）

1. `PROGRESS.md` — 目前進度卡在哪、下一步是什麼
2. `SPEC.md` — 技術規格、硬性約束（違反視為缺陷）、關鍵決策理由

不要略過這兩份文件直接看程式碼——許多約束（如 `contentHint` 必須用 `'text'`、`ICEServers` 必須留空）不會從程式碼本身看出來為什麼要這樣做。

## 專案性質

- 語言：Go（後端 SFU + 伺服器）+ 原生 HTML/JS（前端，無框架、無建置流程）
- 架構：老師瀏覽器 `getDisplayMedia` → 本地 Go+Pion SFU（單一執行檔，非雲端）→ 學生瀏覽器 WebRTC 播放
- 開發模式：**Spec-driven**，`SPEC.md` 是規格真理來源，程式碼與其衝突時以 SPEC.md 為準

## 慣例

- 每完成 `PROGRESS.md` 中一個 checkbox 就 commit，訊息標明對應 Phase
- 目前處於 **Phase 2（SFU 多人扇出）**，程式邏輯完成但尚待多裝置實機驗證，見 PROGRESS.md
- 使用 codebase-memory MCP 前，先確認已有程式碼可供索引（已有程式碼，可索引）

## 常用指令

```bash
go run .                    # 啟動伺服器（本地測試）
go build -o broadcaster.exe .   # 編譯 Windows 執行檔
GOOS=darwin GOARCH=amd64 go build -o broadcaster-mac .  # 跨平台編譯 macOS
```

## 給 Codex 或其他 agent 接手

也請讀 `AGENTS.md`（內容與本檔一致，供 Codex 讀取慣例的檔名）。
