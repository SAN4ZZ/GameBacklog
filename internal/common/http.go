package common

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// Каждый обработчик возвращает данные для JSON-ответа или ошибку.
type Handler func(*http.Request) (any, error)

// Route регистрирует адрес и одинаково оформляет ответы обоих сервисов.
func Route(mux *http.ServeMux, path string, handle Handler) {
	mux.HandleFunc(path, func(w http.ResponseWriter, request *http.Request) {
		result, err := handle(request)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}

// writeError отличает отсутствие записи в базе от остальных ошибок запроса.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if err == sql.ErrNoRows {
		status = http.StatusNotFound
	}
	http.Error(w, err.Error(), status)
}
