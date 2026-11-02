package storage

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectToDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func TestText(db *sql.DB) (string, error) {
	var text string
	err := db.QueryRow("SELECT text FROM test LIMIT 1").Scan(&text)
	if err != nil {
		return "", err
	}
	return text, nil
}
