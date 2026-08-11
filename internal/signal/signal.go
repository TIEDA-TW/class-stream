// Package signal 提供 Phase 1 最小可行的 WebSocket 信令與單一轉發邏輯。
//
// Phase 1 的目的只有一個：證明 iOS Safari 能在自簽憑證下播放本地 WebRTC 畫面，
// 且文字清晰可辨（見 PROGRESS.md Phase 1、SPEC.md §8）。
// 因此這裡刻意先只支援「一位老師 + 一位學生」的直接轉發，尚未實作多人 SFU 扇出
// （那是 Phase 2 的範圍，見 SPEC.md §7 internal/sfu/sfu.go）。
//
// 硬性約束（SPEC.md §2、§5）在這個最小版本裡已經套用：
//   - ICEServers 留空（不使用 STUN/TURN）
//   - SDP 只保留 H.264
package signal

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // 純區網教學工具，同網段內不做來源限制
}

// message 是老師端／學生端與伺服器之間交換的信令封包。
type message struct {
	Type string          `json:"type"` // "offer" | "answer" | "candidate"
	Data json.RawMessage `json:"data"`
}

// h264OnlyMediaEngine 建立只註冊 H.264 的 MediaEngine，符合 SPEC.md §2.7 / §4。
func h264OnlyMediaEngine() (*webrtc.MediaEngine, error) {
	m := &webrtc.MediaEngine{}
	h264 := webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeH264,
			ClockRate:   90000,
			SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f",
		},
		PayloadType: 102,
	}
	if err := m.RegisterCodec(h264, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, err
	}
	return m, nil
}

// noSTUNConfig 回傳空 ICEServers 設定 — SPEC.md §2.2 的硬性約束：
// 同一區域網路內設備可直接以私有 IP 互連，不需要外部 STUN/TURN 協助。
func noSTUNConfig() webrtc.Configuration {
	return webrtc.Configuration{ICEServers: []webrtc.ICEServer{}}
}

// Hub 是 Phase 1 的最小轉發中樞：老師的 track 直接轉送給目前唯一連線的學生。
type Hub struct {
	mu           sync.Mutex
	teacherTrack *webrtc.TrackLocalStaticRTP
}

func NewHub() *Hub {
	return &Hub{}
}

// HostHandler 處理老師端的 WebSocket 信令連線：接收 offer、建立 answer，
// 並把收到的 track 存起來供學生端訂閱。
func (h *Hub) HostHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("host upgrade error:", err)
		return
	}
	defer conn.Close()

	m, err := h264OnlyMediaEngine()
	if err != nil {
		log.Println("media engine error:", err)
		return
	}
	api := webrtc.NewAPI(webrtc.WithMediaEngine(m))

	pc, err := api.NewPeerConnection(noSTUNConfig())
	if err != nil {
		log.Println("host pc error:", err)
		return
	}
	defer pc.Close()
	defer func() {
		// 老師端連線結束（含主動結束廣播、關閉分頁、網路中斷）時清除 teacherTrack，
		// 避免新加入的學生連到一條已經沒有人在餵資料的死 track。
		h.mu.Lock()
		h.teacherTrack = nil
		h.mu.Unlock()
	}()

	var wsMu sync.Mutex
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		candJSON, _ := json.Marshal(c.ToJSON())
		wsMu.Lock()
		conn.WriteJSON(message{Type: "candidate", Data: candJSON})
		wsMu.Unlock()
	})
	pc.OnICEConnectionStateChange(func(s webrtc.ICEConnectionState) {
		log.Println("host ICE state:", s)
	})

	pc.OnTrack(func(remote *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		local, err := webrtc.NewTrackLocalStaticRTP(remote.Codec().RTPCodecCapability, "screen", "teacher")
		if err != nil {
			log.Println("local track error:", err)
			return
		}
		h.mu.Lock()
		h.teacherTrack = local
		h.mu.Unlock()

		// 定期送出 PLI（Picture Loss Indication），要求老師端編碼器送出關鍵影格。
		// 沒有這個，瀏覽器編碼器在沒被要求前不會主動送關鍵幀，學生端會永遠黑畫面
		// （SPEC.md §5 "PLI on join"；Phase 1 先用定期送出簡化實作，
		// 順便也能從封包遺失中恢復，Phase 2 SFU 再改成精準的 on-join 觸發）。
		go func() {
			ticker := time.NewTicker(3 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				if err := pc.WriteRTCP([]rtcp.Packet{
					&rtcp.PictureLossIndication{MediaSSRC: uint32(remote.SSRC())},
				}); err != nil {
					return
				}
			}
		}()

		buf := make([]byte, 1500)
		for {
			n, _, err := remote.Read(buf)
			if err != nil {
				return
			}
			if _, err := local.Write(buf[:n]); err != nil {
				return
			}
		}
	})

	runSignaling(conn, pc, &wsMu)
}

// ViewerHandler 處理學生端的 WebSocket 信令連線：建立 PeerConnection、
// 把目前的老師畫面 track 加進去、送出 offer 給學生。
// PLI on join（SPEC.md §5）：學生加入時向老師端請求關鍵影格，
// 這裡先用最簡單的方式 —— 每次有新學生加入就對 teacherTrack 標記需要關鍵影格。
// 完整的 PLI RTCP 回送邏輯在 Phase 2 SFU 中實作。
func (h *Hub) ViewerHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("viewer upgrade error:", err)
		return
	}
	defer conn.Close()

	h.mu.Lock()
	track := h.teacherTrack
	h.mu.Unlock()
	if track == nil {
		conn.WriteJSON(message{Type: "error", Data: json.RawMessage(`"teacher not broadcasting yet"`)})
		return
	}

	m, err := h264OnlyMediaEngine()
	if err != nil {
		log.Println("media engine error:", err)
		return
	}
	api := webrtc.NewAPI(webrtc.WithMediaEngine(m))

	pc, err := api.NewPeerConnection(noSTUNConfig())
	if err != nil {
		log.Println("viewer pc error:", err)
		return
	}
	defer pc.Close()

	var wsMu sync.Mutex
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		candJSON, _ := json.Marshal(c.ToJSON())
		wsMu.Lock()
		conn.WriteJSON(message{Type: "candidate", Data: candJSON})
		wsMu.Unlock()
	})
	pc.OnICEConnectionStateChange(func(s webrtc.ICEConnectionState) {
		log.Println("viewer ICE state:", s)
	})

	if _, err := pc.AddTrack(track); err != nil {
		log.Println("add track error:", err)
		return
	}

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		log.Println("create offer error:", err)
		return
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		log.Println("set local description error:", err)
		return
	}

	offerJSON, _ := json.Marshal(offer)
	wsMu.Lock()
	err = conn.WriteJSON(message{Type: "offer", Data: offerJSON})
	wsMu.Unlock()
	if err != nil {
		return
	}

	for {
		var msg message
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "answer":
			var answer webrtc.SessionDescription
			if err := json.Unmarshal(msg.Data, &answer); err != nil {
				log.Println("answer unmarshal error:", err)
				continue
			}
			if err := pc.SetRemoteDescription(answer); err != nil {
				log.Println("set remote description error:", err)
			}
		case "candidate":
			var cand webrtc.ICECandidateInit
			if err := json.Unmarshal(msg.Data, &cand); err != nil {
				log.Println("candidate unmarshal error:", err)
				continue
			}
			if err := pc.AddICECandidate(cand); err != nil {
				log.Println("add ice candidate error:", err)
			}
		}
	}
}

// runSignaling 處理老師端 offer/answer 交換的通用迴圈。
// wsMu 與 OnICECandidate callback 共用，避免併發寫入同一個 WebSocket 連線。
func runSignaling(conn *websocket.Conn, pc *webrtc.PeerConnection, wsMu *sync.Mutex) {
	for {
		var msg message
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "offer":
			var offer webrtc.SessionDescription
			if err := json.Unmarshal(msg.Data, &offer); err != nil {
				log.Println("offer unmarshal error:", err)
				continue
			}
			if err := pc.SetRemoteDescription(offer); err != nil {
				log.Println("set remote description error:", err)
				continue
			}
			answer, err := pc.CreateAnswer(nil)
			if err != nil {
				log.Println("create answer error:", err)
				continue
			}
			if err := pc.SetLocalDescription(answer); err != nil {
				log.Println("set local description error:", err)
				continue
			}
			answerJSON, _ := json.Marshal(answer)
			wsMu.Lock()
			conn.WriteJSON(message{Type: "answer", Data: answerJSON})
			wsMu.Unlock()
		case "candidate":
			var cand webrtc.ICECandidateInit
			if err := json.Unmarshal(msg.Data, &cand); err != nil {
				log.Println("candidate unmarshal error:", err)
				continue
			}
			if err := pc.AddICECandidate(cand); err != nil {
				log.Println("add ice candidate error:", err)
			}
		}
	}
}
