package migration

import (
	"database/sql"
	"fmt"

	"github.com/hiroki-pixel/url-shortener/sql/schema"
	"github.com/pressly/goose/v3"
)

func Run(db *sql.DB) error {
	// ① 埋め込みSQLをgooseに渡す
	goose.SetBaseFS(schema.Migrations)
	// ② PostgreSQLのDialectを設定する
	err := goose.SetDialect("postgres")
	if err != nil {
		return fmt.Errorf("SetDialect failed: %w", err)
	}
	// ③ Migrationを適用する
	err = goose.Up(db, ".")
	if err != nil {
		return fmt.Errorf("goose Up failed: %w", err)
	}
	return nil
}
