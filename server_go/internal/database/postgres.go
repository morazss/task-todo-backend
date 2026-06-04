package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDB() {
	// DSN из окружения с запасным значением по умолчанию
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:password@localhost:5432/todo_db?sslmode=disable"
	}

	var err error
	DB, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v\n", err)
	}

	if err = DB.Ping(context.Background()); err != nil {
		log.Fatalf("БД недоступна: %v\n", err)
	}

	fmt.Println("Успешно подключено к PostgreSQL!")
}
