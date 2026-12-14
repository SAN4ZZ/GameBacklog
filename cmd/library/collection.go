package main

import (
	"backlog/internal/common"
	"net/http"
)

// listEntries сортирует игры по статусу и номеру. Пустой фильтр пропускает все записи.
func (service *library) listEntries(request *http.Request) (any, error) {
	userID := request.PathValue("id")
	filters := request.URL.Query()
	const query = `select coalesce(jsonb_agg(
    data || jsonb_build_object('game_id', game_id)
    order by data->>'Status', game_id
 ), '[]')
 from entries
 where user_id = $1
   and ($2 = '' or data->>'Status' = $2)
   and ($3 = '' or data->>'Favorite' = $3)`
	return common.Query(service.db, query, userID, filters.Get("status"), filters.Get("favorite"))
}

// userStats считает игры, завершённые прохождения и часы одного пользователя.
func (service *library) userStats(request *http.Request) (any, error) {
	const query = `select jsonb_build_object(
    'games', count(*),
    'completed', count(*) filter (where data->>'Status' = 'completed'),
    'hours', coalesce(sum((data->>'Hours')::numeric), 0)
 )
 from entries where user_id = $1`
	return common.Query(service.db, query, request.PathValue("id"))
}
