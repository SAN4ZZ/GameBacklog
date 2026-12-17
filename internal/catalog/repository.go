package catalog

import (
	"context"
	"encoding/json"

	pb "backlog/api"
	"backlog/internal/common"
)

// searchGames ищет игры по части названия.
func (service *Service) searchGames(title string) (any, error) {
	const query = `select coalesce(jsonb_agg(
    data || jsonb_build_object('id', id) order by id
 ), '[]')
 from games
 where data->>'title' ilike '%' || $1 || '%'`
	return common.Query(service.db, query, title)
}

// insertGame сохраняет новую карточку и возвращает её с номером.
func (service *Service) insertGame(data json.RawMessage) (any, error) {
	const query = `insert into games(data) values($1)
 returning data || jsonb_build_object('id', id)`
	return common.Query(service.db, query, data)
}

// updateGame объединяет новые поля со старой карточкой.
func (service *Service) updateGame(data json.RawMessage, id string) (any, error) {
	const query = `update games set data = data || $1::jsonb where id=$2
 returning data || jsonb_build_object('id', id)`
	return common.Query(service.db, query, data, id)
}

// gameStatistics считает общую статистику по событиям из Kafka.
func (service *Service) gameStatistics(id string) (any, error) {
	const query = `select jsonb_build_object(
    'completed', count(*) filter (where data->>'Status' = 'completed'),
    'average_rating', avg((data->>'Rating')::int)
 )
 from projection where game_id=$1`
	return common.Query(service.db, query, id)
}

// gameCard читает одну карточку для HTTP и gRPC. Номер из таблицы имеет приоритет над полем в JSON.
func (service *Service) gameCard(ctx context.Context, id int64) (json.RawMessage, error) {
	const query = "select data || jsonb_build_object('id',id) from games where id=$1"
	var data []byte
	err := service.db.QueryRowContext(ctx, query, id).Scan(&data)
	return data, err
}

// revision возвращает версию каталога для ключа Redis.
func (service *Service) revision(ctx context.Context) (string, error) {
	var version string
	err := service.db.QueryRowContext(ctx, "select revision::text from catalog_version").Scan(&version)
	return version, err
}

// decodeGame собирает одну игру из двух колонок таблицы games.
func decodeGame(id int64, data []byte) (*pb.Game, error) {
	var game pb.Game
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, err
	}
	game.Id = id
	return &game, nil
}

// otherGames загружает кандидатов в порядке ID для стабильной сортировки.
func (service *Service) otherGames(ctx context.Context, gameID int64) ([]*pb.Game, error) {
	const query = "select id,data from games where id<>$1 order by id"
	rows, err := service.db.QueryContext(ctx, query, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []*pb.Game
	for rows.Next() {
		var id int64
		var data []byte
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		candidate, err := decodeGame(id, data)
		if err != nil {
			return nil, err
		}

		games = append(games, candidate)
	}
	return games, rows.Err()
}
