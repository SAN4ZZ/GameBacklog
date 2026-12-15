package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	pb "backlog/api"
	"backlog/internal/common"
	"backlog/internal/store"
)

// routes связывает запросы сайта с функциями каталога.
func routes(db store.Pool) http.Handler {
	service := &catalog{db: db}
	mux := http.NewServeMux()
	common.Route(mux, "GET /games", service.listGames)
	common.Route(mux, "GET /games/{id}", service.getCard)
	common.Route(mux, "POST /games", service.createGame)
	common.Route(mux, "PATCH /games/{id}", service.editGame)
	common.Route(mux, "GET /games/{id}/stats", service.gameStats)
	return mux
}

// listGames ищет часть названия без учёта регистра. Пустая строка даёт весь каталог.
func (service *catalog) listGames(request *http.Request) (any, error) {
	const query = `select coalesce(jsonb_agg(
    data || jsonb_build_object('id', id) order by id
 ), '[]')
 from games
 where data->>'title' ilike '%' || $1 || '%'`
	return common.Query(service.db, query, request.URL.Query().Get("q"))
}

// getCard добавляет номер из отдельной колонки к JSON с описанием игры.
func (service *catalog) getCard(request *http.Request) (any, error) {
	const query = "select data || jsonb_build_object('id', id) from games where id=$1"
	return common.Query(service.db, query, request.PathValue("id"))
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
func (service *catalog) createGame(request *http.Request) (any, error) {
	data, game, err := readGame(request)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(game.Title) == "" || game.Genre == "" {
		return nil, errors.New("title and genre required")
	}
	const query = `insert into games(data) values($1)
 returning data || jsonb_build_object('id', id)`
	return common.Query(service.db, query, data)
}

// editGame объединяет сохранённые поля и изменения с помощью оператора PostgreSQL ||.
func (service *catalog) editGame(request *http.Request) (any, error) {
	data, _, err := readGame(request)
	if err != nil {
		return nil, err
	}
	const query = `update games set data = data || $1::jsonb where id=$2
 returning data || jsonb_build_object('id', id)`
	return common.Query(service.db, query, data, request.PathValue("id"))
}

// gameStats считает статистику по последнему событию каждого пользователя из Kafka.
func (service *catalog) gameStats(request *http.Request) (any, error) {
	const query = `select jsonb_build_object(
    'completed', count(*) filter (where data->>'Status' = 'completed'),
    'average_rating', avg((data->>'Rating')::int)
 )
 from projection where game_id=$1`
	return common.Query(service.db, query, request.PathValue("id"))
}
