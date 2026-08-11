# AGENTS.md

給 Codex（或其他讀取此檔的 agent）：本專案的開發前必讀文件是 **`PROGRESS.md`**（目前進度）與 **`SPEC.md`**（技術規格與硬性約束，違反視為缺陷）。

`CLAUDE.md` 內容與本檔一致，是給 Claude Code 讀的同一份專案摘要——兩者可視為同一份文件的兩個檔名，任一 agent 接手都遵循同一套規格與進度追蹤，不需要另外同步。

摘要：老師端瀏覽器擷取畫面 → 本地 Go+Pion SFU（單一執行檔，非雲端，STUN/TURN 留空）→ 學生瀏覽器 WebRTC 播放，純區域網路、零安裝、H.264、目標延遲 <150ms、支援 20+ 台。Phase 1（iOS Safari 自簽憑證可行性）已通過驗證。目前處於 Phase 2（SFU 多人扇出），程式邏輯已完成、build 通過，尚待多裝置實機驗證。

常用指令：
```bash
go run .
go build -o broadcaster.exe .
```
