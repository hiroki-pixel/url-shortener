package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/hiroki-pixel/url-shortener/internal/app"
)

func main() {
	mux, db, err := app.SetupApplication()
	if err != nil {
		log.Fatalf("アプリケーション初期化失敗： %v", err)
	}

	defer db.Close()

	fmt.Println("Server is Runnning")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("HTTP Server 起動エラー", err)
	}
}
