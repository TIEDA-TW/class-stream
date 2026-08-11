# SPEC — 3D Code-Broadcaster

本文件是本專案的技術規格與硬性約束來源。任何實作（不論由 Claude Code、Codex，或人類接手）都必須遵守此文件；若程式碼與本文件衝突，以本文件為準，並回頭修正程式碼或提出修改本文件的理由。

規劃過程的完整脈絡（需求討論、方案比較、被否決的替代方案）保存在
`~/.claude/plans/target-requirements-wise-quilt.md`（Claude Code 的計畫檔）。本文件是給任何開發者/agent 接手時的**唯一必讀規格**，不需要回頭讀那份計畫檔也能開始開發。

---

## 1. 系統目的

教室內老師（Host）把螢幕畫面即時廣播給最多 20+ 台學生設備（Viewer），用於教授 Roblox Studio 與 Minecraft Education。畫面含靜態程式碼文字（需清晰可辨）與動態 3D 遊戲畫面（需流暢）。**不傳輸聲音。**

## 2. 硬性約束（Non-negotiable）

這些約束在規劃階段已與使用者確認，違反其中任何一項視為缺陷：

1. **純區域網路離線運作。** 系統不得依賴任何網際網路服務才能運作。SFU 伺服器是老師電腦上執行的本地程式，不是雲端服務。
2. **STUN/TURN 伺服器設定必須留空。** `webrtc.Configuration.ICEServers` 必須是空陣列。理由：同一區域網路內的設備彼此可直接用私有 IP 建立連線，不需要外部 STUN 協助 NAT 穿透；加入 STUN 會造成不必要的對外連線，違反約束 1，且徒增延遲。
3. **學生端零安裝。** Viewer 頁面必須是純 HTML5 + WebRTC，相容 iOS Safari、Android Chrome、桌面瀏覽器，不得要求安裝 App 或瀏覽器外掛。
4. **老師端零終端機操作。** 執行檔雙擊即可運作：自動啟動伺服器、自動開啟預設瀏覽器導向教師頁。不得要求老師輸入指令或網址。
5. **延遲目標：100–150ms 端到端。**
6. **並行負載：單一 AP 下穩定支援 20+ 台異構設備，連續 2 小時不斷線、延遲不累積。**
7. **編碼器強制 H.264。** 不使用 VP8/VP9（理由見 §4）。
8. **碼率上限 2.5 Mbps，解析度 1080p，幀率 15–24fps。**
9. **單一執行檔交付。** 使用 Go `embed` 套件將所有網頁資源內嵌，跨平台編譯 Windows `.exe` 與 macOS 執行檔。

## 3. 架構

```
老師 Chrome/Edge (getDisplayMedia, 硬體 H.264 編碼)
        │ WebRTC 上行 (1條, ~2Mbps)
        ▼
Go 單一執行檔 (本地執行, 非雲端)
  ├─ HTTPS 靜態網頁伺服器 (embed: host.html, viewer.html)
  ├─ WebSocket 信令 (offer/answer/ICE exchange)
  ├─ Pion SFU (單一上行 track 扇出至多個下行)
  ├─ 自簽憑證自動產生 (首次啟動)
  └─ 自動開啟預設瀏覽器 → 教師頁
        │ WebRTC 下行 (最多20+條, 各~2Mbps)
        ▼
學生瀏覽器 × 20+ (iOS Safari / Android Chrome / 桌面瀏覽器)
```

## 4. 關鍵技術決策與理由

| 決策 | 理由 |
|---|---|
| WebRTC，非 WebSocket+JSMPEG | JSMPEG(MPEG1) 在 2.5Mbps 內無法呈現可辨識的 1080p 程式碼文字；20台 JS 軟解會讓平板過熱掉幀 |
| Go + Pion 自建 SFU，非 MediaMTX | 需要對碼率、關鍵影格、`degradationPreference` 有完全控制權，達成文字清晰度目標 |
| 老師端用瀏覽器 `getDisplayMedia`，非原生擷取程式 | 免寫兩套 OS 權限程式碼；瀏覽器本身呼叫硬體編碼器，無畫質損失 |
| H.264，非 VP8/VP9 | iOS Safari 對 H.264 有硬體解碼；VP8 在舊 iPad 是軟解，1080p 會掉幀發燙。且 VP9 + `contentHint='detail'` 有已知 bug 會把 framerate 鎖在 5fps ([webrtc issue 42223195](https://issues.webrtc.org/issues/42223195)) |
| 自簽憑證 + 一次性信任警告 | `getDisplayMedia` 需要 secure context；老師走 `localhost` 天然滿足，學生走 LAN IP 需要 HTTPS。使用者已確認接受首次連線的瀏覽器警告，換取零安裝 |

## 5. 前端實作細節（不可省略的參數）

```js
// 老師端：擷取後的 track 設定
const track = stream.getVideoTracks()[0];
track.contentHint = 'text';   // 不是 'detail' — 見上表 VP9 bug 說明；'text' 對程式碼/投影片最合適

const sender = pc.addTrack(track, stream);
const params = sender.getParameters();
if (!params.encodings) params.encodings = [{}];
params.degradationPreference = 'maintain-resolution'; // 頻寬吃緊時降幀率、不降解析度，避免文字糊掉
params.encodings[0].maxBitrate = 2_500_000;
params.encodings[0].maxFramerate = 24;
await sender.setParameters(params);
```

- **SDP codec 過濾：** offer/answer 協商時只保留 H.264 payload types，過濾掉 VP8/VP9/AV1。
- **PLI on join：** 每個新學生加入時，SFU 必須主動向老師端的 PeerConnection 送出 PLI（Picture Loss Indication），要求立即產生關鍵影格，否則新加入者會盯著黑畫面等待數秒。
- **ICEServers 留空：** `webrtc.Configuration{ICEServers: []webrtc.ICEServer{}}`（見 §2.2）。

## 5.5 UI 需求（Phase 3 起適用）

- **結束廣播控制：** 老師頁需有明確的「結束廣播」按鈕，且老師直接點瀏覽器原生分享列的「停止分享」（track 的 `onended` 事件）也必須走同一套清理流程（停止 track、關閉 PeerConnection、關閉 WebSocket、伺服器端清除 `teacherTrack`）。伺服器端若沒有在老師斷線時清除已快取的 track，新加入的學生會連到一條沒有人餵資料的死 track。
- **操作說明頁（`/help`）：** 靜態頁面，內容涵蓋各瀏覽器/裝置的自簽憑證信任警告處理步驟（iOS Safari、Android Chrome、桌面版 Chrome/Edge 各自的畫面與點擊路徑不同，需分別列出）、Windows 防火牆允許步驟、連不上時的排查清單（同網段確認、Wi-Fi 延伸器中繼 vs 獨立路由模式）。
- **中英文切換：** 不引入前端框架或建置流程（維持純 vanilla HTML/JS，§9 單一執行檔約束的延伸）。採 `data-i18n` 屬性 + 共用字典檔 `web/lang.js` 的極簡作法，切換狀態存 `localStorage`，預設 `zh-Hant`。

## 6. 資料流與隱私（用於向老師/家長說明）

- 畫面資料路徑：老師筆電 → 教室 Wi-Fi 路由器 → 學生設備。**不經過任何網際網路節點。**
- 學生連線的網址是區域網路位址（如 `https://192.168.1.50:8443`），此網段在教室外部路由器上不可路由，無法從教室外連線。
- WebRTC 媒體傳輸強制使用 DTLS-SRTP 加密（規範強制、不可關閉），同網路監聽封包也只會看到加密內容。
- 因 STUN/TURN 留空（§2.2），沒有任何連線會嘗試連到教室網路以外的伺服器。

## 6.5 多教室並存

同一棟建物內若有多間教室同時使用本系統，**不需要任何房間/配對機制**——每間教室的老師各自在自己的電腦上執行 `broadcaster.exe`，各自是一個獨立、互不相通的伺服器（不同機器、不同 LAN IP）。學生掃描的 QR Code 直接對應自己教室老師那台電腦，天生互不干擾，不會連錯教室。

- **教室標籤（UI 輔助辨識，非路由機制）：** 老師頁可設定教室名稱（如「教室A / 王老師」），透過 `/api/classroom-label` 存到執行檔快取目錄下的 `classroom-label.txt`，並顯示於老師頁與學生頁（學生頁以醒目色塊呈現），讓學生若不慎連到隔壁教室的網址能立刻察覺。
- **共用 Wi-Fi AP 的限制（基礎設施問題，非軟體可解）：** 若多間教室共用同一台實體 AP，各教室的頻寬會疊加（例如兩間教室各 20 台 × 2.5Mbps ≈ 100Mbps），可能塞爆該 AP 的無線電時間。正常配置是每間教室各自有獨立 AP，此時各教室廣播互不影響。部署前務必向使用者確認 AP 配置。

## 7. 目錄結構

```
/main.go                  程式進入點：啟動 HTTPS 伺服器、產生憑證、開啟瀏覽器、
                           所有 HTTP route 註冊（含 /api/* 與靜態頁面）
/internal/certgen/        自簽憑證產生
/internal/sfu/sfu.go      Hub：Pion PeerConnection 管理、單一 track 扇出給多學生、
                           PLI 處理（on-join + 定期）、WebSocket 信令
/web/host.html            教師頁：QR Code、開始/結束廣播、教室標籤、連線學生數、說明頁連結
/web/viewer.html          學生頁：全螢幕 video、自動重連、教室標籤徽章
/web/help.html            操作說明頁（各瀏覽器憑證信任步驟、防火牆、疑難排解）
/web/lang.js              極簡中英文切換
/PROGRESS.md              開發進度追蹤（見該檔案，任何 agent 接手前先讀）
/CLAUDE.md                給 Claude Code 的專案摘要與慣例
/AGENTS.md                給 Codex 的專案摘要（指向本檔與 CLAUDE.md）
```

## 8. 驗收標準

- **延遲：** 老師端顯示毫秒計時器並廣播，用手機同時拍下雙螢幕比對數字差，需 <150ms。
- **文字清晰度：** 廣播 Roblox Studio 實際 Script 畫面，iPad 上確認小字（含註解）可辨讀。
- **20 台負載：** 必須實機測試（非瀏覽器分頁模擬），觀察 2 小時內是否掉線或延遲累積。
- **iOS Safari 相容性：** 此為最大風險項，第一階段必須先以實體 iPad 驗證自簽憑證下的播放是否成功，才能進入後續階段。
