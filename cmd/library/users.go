package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"backlog/internal/common"
)

// createUser проверяет имя и возвращает аккаунт с номером, который выдал PostgreSQL.
func (service *library) createUser(request *http.Request) (any, error) {
	var user struct{ Name string }
	err := json.NewDecoder(request.Body).Decode(&user)
	if err != nil || strings.TrimSpace(user.Name) == "" {
		return nil, errors.New("name required")
	}
	return common.Query(service.db, "insert into users(name) values($1) returning to_jsonb(users)", user.Name)
}

// listUsers возвращает аккаунты для экрана выбора пользователя.
func (service *library) listUsers(request *http.Request) (any, error) {
	return common.Query(service.db, "select coalesce(jsonb_agg(users order by id),'[]') from users")
}

// getUser берёт номер аккаунта из адреса запроса.
func (service *library) getUser(request *http.Request) (any, error) {
	return common.Query(service.db, "select to_jsonb(users) from users where id=$1", request.PathValue("id"))
}
