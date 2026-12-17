package library

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// createUser проверяет имя и возвращает аккаунт с номером, который выдал PostgreSQL.
func (service *Service) createUser(request *http.Request) (any, error) {
	var user struct{ Name string }
	err := json.NewDecoder(request.Body).Decode(&user)
	if err != nil || strings.TrimSpace(user.Name) == "" {
		return nil, errors.New("name required")
	}
	return service.insertUser(user.Name)
}

// listUsers возвращает аккаунты для экрана выбора пользователя.
func (service *Service) listUsers(request *http.Request) (any, error) {
	return service.allUsers()
}

// getUser берёт номер аккаунта из адреса запроса.
func (service *Service) getUser(request *http.Request) (any, error) {
	return service.userByID(request.PathValue("id"))
}
