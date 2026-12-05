package app

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"github.com/hiroki-pixel/url-shortener/handler"
	"github.com/hiroki-pixel/url-shortener/internal/database"
	"github.com/hiroki-pixel/url-shortener/repository"
	"github.com/hiroki-pixel/url-shortener/service"
)

func SetupApplication() (http.Handler, *sql.DB, error) {

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		return nil, nil, fmt.Errorf("baseURL is not found")
	}

	//DBへの接続確認
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, nil, fmt.Errorf("DB接続先の環境変数を確認してください。")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, nil, fmt.Errorf("DB Open不可: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("DB Connect不可: %w", err)
	}
	fmt.Println("DB接続完了")

	//DBとの接続窓口たるdbを使って、sqlcで作成したメソッドを持つqueriesにする。
	queries := database.New(db)

	//Routerの作成
	mux := http.NewServeMux()

	//作成したRouter(つまり、mux)にhandlerを登録する
	//Post /usersのルーティング
	//依存関係の部品を順番に組み立てる
	userRepository := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepository)
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		handler.HandleCreateUser(w, r, userService)
	})
	//Post /sessionsのルーティング
	sessionRepository := repository.NewSessionRepository(queries)
	sessionService := service.NewSessionService(sessionRepository)
	mux.HandleFunc("POST /sessions", func(w http.ResponseWriter, r *http.Request) {
		handler.HandleCreateSession(w, r, sessionService)
	})

	// GET /{short_code}のルーティング
	urlRepository := repository.NewURLRepository(queries)
	urlService := service.NewURLService(urlRepository)
	mux.HandleFunc("GET /{short_code}", func(w http.ResponseWriter, r *http.Request) {
		handler.HandleRedirect(w, r, urlService)
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	//認証後に呼びたいHandler関数の用意をする。つまり、POST /urlsとGET /urls
	// POST / urlsに関してbaseURLが必須になるので引数に追加
	createURLHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.HandleCreateURL(w, r, urlService, baseURL)
	})

	listURLHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.HandleListURL(w, r, urlService, baseURL)
	})

	// authMiddleware(認証が必要なPOST /urls, GET /urls の利用のために必要)のルーティング
	mux.Handle("POST /urls", authMiddleware(sessionService, createURLHandler))
	mux.Handle("GET /urls", authMiddleware(sessionService, listURLHandler))

	return mux, db, nil
}
