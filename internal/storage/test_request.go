package storage

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestText(db *sql.DB) (string, error) {
	var text string
	err := db.QueryRow("SELECT text FROM test LIMIT 1").Scan(&text)
	if err != nil {
		return "", err
	}
	return text, nil
}

func GetItem(db *sql.DB, id int) (string, error) {
	var text string
	err := db.QueryRow("SELECT text FROM test where id = $1", id).Scan(&text)
	return text, err
}
