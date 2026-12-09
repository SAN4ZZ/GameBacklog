package common

import (
	"database/sql"
	"encoding/json"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"time"
)

func DB() *sql.DB {
	db, e := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	for i := 0; i < 60; i++ {
		if db.Ping() == nil {
			return db
		}
		time.Sleep(time.Second)
	}
	log.Fatal("database unavailable")
	return nil
}

type Handler func(http.ResponseWriter, *http.Request) (any, error)

func Route(m *http.ServeMux, path string, h Handler) {
	m.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		v, e := h(w, r)
		if e != nil {
			code := 400
			if e == sql.ErrNoRows {
				code = 404
			}
			http.Error(w, e.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	})
}
func Query(db *sql.DB, q string, args ...any) (any, error) {
	var b []byte
	e := db.QueryRow(q, args...).Scan(&b)
	return json.RawMessage(b), e
}
