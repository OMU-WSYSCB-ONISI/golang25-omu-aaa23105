package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")

	// 以下に実装してください

	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/webfortune", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		fortunes := []string{"大吉", "中吉", "吉", "小吉", "末吉", "凶"}
		result := fortunes[rand.Intn(len(fortunes))]

		fmt.Fprintf(w, "今の運勢は%sです\n", result)
	})

		fmt.Println("Launch Server...")
	http.ListenAndServe(":8080", nil)
}

