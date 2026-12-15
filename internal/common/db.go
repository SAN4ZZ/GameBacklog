package common

import (
	"database/sql"
	"encoding/json"
	"log"
	"os"
	"time"

	"backlog/internal/store"
	// Регистрируем драйвер PostgreSQL под именем pgx.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB подключается к базе текущего сервиса и ждёт запуска PostgreSQL до 60 попыток.
func DB() store.Pool {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	for attempt := 1; attempt <= 60; attempt++ {
		if db.Ping() == nil {
			return db
		}
		time.Sleep(time.Second)
	}
	log.Fatal("database unavailable")
	return nil
}

// Query читает одну колонку с готовым JSON. RawMessage сохраняет его как объект или массив.
func Query(db store.Pool, query string, args ...any) (any, error) {
	var data []byte
	err := db.QueryRow(query, args...).Scan(&data)
	return json.RawMessage(data), err
}
