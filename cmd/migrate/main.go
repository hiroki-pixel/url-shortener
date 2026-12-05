package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/hiroki-pixel/url-shortener/internal/migration"
	_ "github.com/lib/pq"
)

func handler(ctx context.Context) error {
	//DBへの接続確認
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return fmt.Errorf("DB接続先の環境変数を確認してください。")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("DB Open不可: %w", err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("DB Connect不可: %w", err)
	}
	if err := migration.Run(db); err != nil {
		return fmt.Errorf("Migration failed: %w", err)
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
