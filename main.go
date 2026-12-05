package main

import (
	"log"
	"net/http"
	"os"

	"github.com/hiroki-pixel/url-shortener/internal/app"
	"github.com/joho/godotenv"
)

// コンテキスト内でキーの名前衝突を避けるためにstringをもとに自分専用の新しい型を作る
// authMiddleware及び認証が必要なhandler関数で利用するので、パッケージスコープにて宣言
type contextKey string

const userIDKey contextKey = "user_id"

func main() {
	//環境変数の取得確認
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error Loading .env")
		return
	}

	mux, db, err := app.SetupApplication()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	port := os.Getenv("PORT")
	if port == "" {
		log.Printf("環境変数のPORTを確認してください")
		return
	}
	log.Println("PORT:", port)

	//設定したアドレスとRouterを使用してサーバを起動
	addr := ":" + port
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("HTTPサーバ終了: %v", err)
	}
}
