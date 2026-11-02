package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr   string
	DB_DSN string
}

func LoadSet() Config {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Ошибка чтения конфигурационного файла.")
	}
	addr := os.Getenv("HTTP_ADDR")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, pass, dbname)
	return Config{
		Addr:   addr,
		DB_DSN: dsn,
	}
}
