// 3D Code-Broadcaster — Phase 1 風險驗證程式。
//
// 目的（見 PROGRESS.md Phase 1、SPEC.md §8）：證明 iOS Safari 能在自簽憑證下
// 播放本地 WebRTC 畫面，且程式碼文字清晰可辨。尚未實作多學生 SFU 扇出（Phase 2）。
//
// 使用方式：
//
//	go run .
//
// 啟動後會自動開啟瀏覽器導向教師頁；教師頁會顯示學生端要輸入的網址（LAN IP + port）。
//
// 由台灣資訊教育發展協會開發，開發過程使用 Claude Code（Anthropic）輔助。
// 本軟體採 MIT License 開源釋出，詳見 LICENSE 與 NOTICE.md。
package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"classroom-broadcaster/internal/certgen"
	"classroom-broadcaster/internal/signal"

	qrcode "github.com/skip2/go-qrcode"
)

const port = "8443"

func main() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = "."
	}
	certDir := filepath.Join(cacheDir, "classroom-broadcaster")
	labelPath := filepath.Join(certDir, "classroom-label.txt")

	cert, err := certgen.EnsureCert(certDir)
	if err != nil {
		log.Fatalf("憑證產生失敗: %v", err)
	}

	hub := signal.NewHub()

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("web", "host.html"))
	})
	mux.HandleFunc("/viewer", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("web", "viewer.html"))
	})
	mux.HandleFunc("/help", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("web", "help.html"))
	})
	mux.HandleFunc("/lang.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("web", "lang.js"))
	})
	mux.HandleFunc("/ws/host", hub.HostHandler)
	mux.HandleFunc("/ws/viewer", hub.ViewerHandler)

	lanIP := certgen.PrimaryLANIP()
	hostURL := fmt.Sprintf("https://localhost:%s/", port)
	viewerURL := fmt.Sprintf("https://%s:%s/viewer", lanIP, port)

	// /api/viewer-info 供 host.html 讀取學生端網址並產生 QR Code，
	// 讓老師端網頁本身就能顯示連線資訊，不需要看終端機（SPEC.md §2.4）。
	// 同時回傳教室標籤，讓學生端能立即確認自己連到正確的教室（多教室並存時的辨識機制，
	// 見 SPEC.md 多教室情境說明 — 各教室各自跑一份執行檔，本來就互不干擾，
	// 標籤只是讓學生若連錯網址時能立刻發現，而非用來做房間路由）。
	mux.HandleFunc("/api/viewer-info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		label, _ := os.ReadFile(labelPath)
		json.NewEncoder(w).Encode(map[string]string{
			"viewerURL": viewerURL,
			"label":     string(label),
		})
	})
	mux.HandleFunc("/api/classroom-label", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			label, _ := os.ReadFile(labelPath)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"label": string(label)})
		case http.MethodPost:
			body, err := io.ReadAll(io.LimitReader(r.Body, 200))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := os.WriteFile(labelPath, body, 0o600); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/qrcode.png", func(w http.ResponseWriter, r *http.Request) {
		png, err := qrcode.Encode(viewerURL, qrcode.Medium, 320)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
	})

	fmt.Println("========================================")
	fmt.Println(" 3D Code-Broadcaster — Phase 1 驗證版")
	fmt.Println("========================================")
	fmt.Printf(" 老師端網址（自動開啟）: %s\n", hostURL)
	fmt.Printf(" 學生端網址（請學生輸入）: %s\n", viewerURL)
	fmt.Println(" 學生首次連線瀏覽器會顯示「不安全」警告，")
	fmt.Println(" 點選「進階」→「繼續前往」即可，之後不再出現。")
	fmt.Println("========================================")

	go openBrowser(hostURL)

	server := &http.Server{
		Addr:      ":" + port,
		Handler:   mux,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}

	log.Fatal(server.ListenAndServeTLS("", ""))
}

// openBrowser 自動開啟系統預設瀏覽器，讓老師端零終端機操作（SPEC.md §2.4）。
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("無法自動開啟瀏覽器，請手動開啟: %s (%v)", url, err)
	}
}
