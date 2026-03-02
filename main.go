package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"strings"

	"SurvivalChessTartanGrid/internal/api"
)

func openBrowser(url string) {
	var err error

	switch runtime.GOOS {
	case "windows":
		// 使用 cmd /c start 是 Windows 最通用的打开 URL 方式
		err = exec.Command("cmd", "/c", "start", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default: // linux / bsd
		err = exec.Command("xdg-open", url).Start()
	}

	if err != nil {
		fmt.Printf("无法自动打开浏览器: %v\n", err)
	}
}

func main() {
	sm := api.NewSessionManager()

	// API 路由
	http.HandleFunc("/api/new", sm.HandleNewGame)
	http.HandleFunc("/api/game/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/move") {
			if r.Method == http.MethodPost {
				sm.HandleMove(w, r)
			}
		} else if strings.HasSuffix(path, "/ai") {
			if r.Method == http.MethodPost {
				sm.HandleAIMove(w, r)
			}
		} else if r.Method == http.MethodGet {
			sm.HandleGetGame(w, r)
		}
	})

	// 静态文件服务与设备检测
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 如果是 API 请求，则由上面的路由处理（虽然这里理论上不会拦截 API）
		if strings.HasPrefix(r.URL.Path, "/api/") {
			return
		}

		ua := strings.ToLower(r.UserAgent())
		isMobile := strings.Contains(ua, "mobile") || strings.Contains(ua, "android") || strings.Contains(ua, "iphone")

		baseDir := "./static/desktop"
		if isMobile {
			baseDir = "./static/mobile"
		}

		// 处理根路径，指向 index.html
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		http.ServeFile(w, r, baseDir+path)
	})

	addr := "127.0.0.1:2888"
	url := "http://" + addr
	fmt.Printf("Server running on %s\n", url)

	// 自动打开浏览器
	go openBrowser(url)

	log.Fatal(http.ListenAndServe(addr, nil))
}
