package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください

	http.HandleFunc("/now", nowhandler)

	fmt.Println("Launch Server...")
	err := http.ListenAndServe("0.0.0.0:8080", nil)
	if err != nil {
		fmt.Println("サーバー起動エラー:", err)
	}
}

func nowhandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(jst)
	timeStr := now.Format("2006年01月02日 15:04:05")

	userAgent := r.Header.Get("User-Agent")

	fmt.Fprintf(w, "今の時刻は %s で、利用しているブラウザは %s です。", timeStr, userAgent)
}

