// Package sfu 提供 Phase 2 的多學生扇出：老師端單一上行 track，
// 透過 Pion 的 TrackLocalStaticRTP（本身即支援多消費者）扇出給任意數量的學生
// PeerConnection。老師端讀取/轉發迴圈沿用 Phase 1 的實作不變；本檔新增的是
// 學生連線登記表與生命週期管理（PROGRESS.md Phase 2）。
//
// 硬性約束（SPEC.md §2、§5）：
//   - ICEServers 留空（不使用 STUN/TURN）
//   - SDP 只保留 H.264
package sfu

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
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

type viewerConn struct {
	pc   *webrtc.PeerConnection
	conn *websocket.Conn
}

// Hub 是廣播中樞：老師的 track 扇出給任意數量的學生 PeerConnection。
type Hub struct {
	mu      sync.RWMutex
	track   *webrtc.TrackLocalStaticRTP
	hostPLI func() // 送 PLI 給目前的老師端 PeerConnection，學生加入時呼叫
	viewers map[string]*viewerConn
}

func NewHub() *Hub {
	return &Hub{viewers: make(map[string]*viewerConn)}
}

// ViewerCount 回傳目前連線的學生數，供老師頁顯示（PROGRESS.md Phase 3 待辦項）。
func (h *Hub) ViewerCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.viewers)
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
	defer h.onHostDisconnect()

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

		sendPLI := func() {
			pc.WriteRTCP([]rtcp.Packet{
				&rtcp.PictureLossIndication{MediaSSRC: uint32(remote.SSRC())},
			})
		}

		h.mu.Lock()
		h.track = local
		h.hostPLI = sendPLI
		h.mu.Unlock()

		// 定期送出 PLI 作為封包遺失的復原手段（見 SPEC.md §5 "PLI on join"）。
		// 精準的「學生加入當下」PLI 由 ViewerHandler 呼叫 h.hostPLI() 觸發，
		// 這裡的定期版本頻率放寬到 10 秒，避免多學生情境下頻繁大型關鍵幀
		// 疊加造成不必要的頻寬尖峰（SPEC.md §2.8 碼率上限）。
		go func() {
			ticker := time.NewTicker(10 * time.Second)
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

// onHostDisconnect 在老師端連線結束時（主動結束廣播、關閉分頁、網路中斷）
// 清除目前的 track，並中斷所有現有學生連線。學生端 viewer.html 已內建
// 3 秒自動重連機制，斷線後會在老師重新開播時自動接上新的 track
// （Phase 2 選擇「斷線讓學生自動重連」而非 ReplaceTrack，見設計討論）。
func (h *Hub) onHostDisconnect() {
	h.mu.Lock()
	h.track = nil
	h.hostPLI = nil
	viewers := make([]*viewerConn, 0, len(h.viewers))
	for _, v := range h.viewers {
		viewers = append(viewers, v)
	}
	h.mu.Unlock()

	for _, v := range viewers {
		v.pc.Close()
		v.conn.Close()
	}
}

// ViewerHandler 處理學生端的 WebSocket 信令連線：建立 PeerConnection、
// 把目前的老師畫面 track 加進去、送出 offer 給學生，並登記進 Hub 供
// 統計與老師斷線時的清理使用。
func (h *Hub) ViewerHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("viewer upgrade error:", err)
		return
	}
	defer conn.Close()

	h.mu.RLock()
	track := h.track
	hostPLI := h.hostPLI
	h.mu.RUnlock()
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

	id := uuid.NewString()
	h.mu.Lock()
	h.viewers[id] = &viewerConn{pc: pc, conn: conn}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.viewers, id)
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
		log.Println("viewer", id, "ICE state:", s)
		// 學生加入且 ICE 連線建立後，向老師端請求一次關鍵影格，
		// 讓新加入者能立刻看到畫面而不用等待下一次定期 PLI（SPEC.md §5 "PLI on join"）。
		if s == webrtc.ICEConnectionStateConnected && hostPLI != nil {
			go hostPLI()
		}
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
