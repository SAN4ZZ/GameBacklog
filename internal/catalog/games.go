package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	pb "backlog/api"
)

// listGames ищет часть названия без учёта регистра. Пустая строка даёт весь каталог.
func (service *Service) listGames(request *http.Request) (any, error) {
	return service.searchGames(request.URL.Query().Get("q"))
}

// getCard добавляет номер из отдельной колонки к JSON с описанием игры.
func (service *Service) getCard(request *http.Request) (any, error) {
	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		return nil, err
	}
	return service.gameCard(request.Context(), id)
}

// readGame проверяет типы полей и сохраняет исходный JSON, чтобы PATCH менял только переданные поля.
func readGame(request *http.Request) (json.RawMessage, *pb.Game, error) {
	var data json.RawMessage
	var game pb.Game
	if err := json.NewDecoder(request.Body).Decode(&data); err != nil {
		return nil, nil, errors.New("invalid game")
	}
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, nil, errors.New("invalid game")
	}
	return data, &game, nil
}

// createGame требует название и жанр для новой игры.
func (service *Service) createGame(request *http.Request) (any, error) {
	data, game, err := readGame(request)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(game.Title) == "" || game.Genre == "" {
		return nil, errors.New("title and genre required")
	}
	return service.insertGame(data)
}

// editGame объединяет сохранённые поля и изменения с помощью оператора PostgreSQL ||.
func (service *Service) editGame(request *http.Request) (any, error) {
	data, _, err := readGame(request)
	if err != nil {
		return nil, err
	}
	return service.updateGame(data, request.PathValue("id"))
}

// gameStats считает статистику по последнему событию каждого пользователя из Kafka.
func (service *Service) gameStats(request *http.Request) (any, error) {
	return service.gameStatistics(request.PathValue("id"))
}
