package main

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	pb "backlog/api"
	"backlog/domain"
)

// GetGame читает игру по номеру. Библиотека вызывает этот метод перед добавлением игры.
func (service *catalog) GetGame(ctx context.Context, id *pb.ID) (*pb.Game, error) {
	var data []byte
	err := service.db.QueryRowContext(ctx, "select data from games where id=$1", id.Id).Scan(&data)
	if err != nil {
		return nil, err
	}
	return decodeGame(id.Id, data)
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

// FindSimilarGames сначала ищет готовый список в Redis, затем при необходимости вычисляет его.
func (service *catalog) FindSimilarGames(ctx context.Context, id *pb.ID) (*pb.Matches, error) {
	game, err := service.GetGame(ctx, id)
	if err != nil {
		return nil, err
	}

	// При изменении каталога триггер из init.sql повышает версию. Старые ключи больше не читаются.
	var version string
	err = service.db.QueryRowContext(ctx, "select revision::text from catalog_version").Scan(&version)
	if err != nil {
		return nil, err
	}
	key := version + ":" + id.String()
	cached := service.cachedMatches(ctx, key)
	if cached != nil {
		return cached, nil
	}

	matches, err := service.compareGames(ctx, game)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(matches)
	if err == nil {
		service.cache.Set(ctx, key, data, time.Minute)
	}
	return matches, nil
}

// cachedMatches возвращает nil и при промахе, и при сбое Redis. Каталог может работать без кэша.
func (service *catalog) cachedMatches(ctx context.Context, key string) *pb.Matches {
	data, err := service.cache.Get(ctx, key).Bytes()
	if err != nil {
		return nil
	}
	var matches pb.Matches
	if json.Unmarshal(data, &matches) != nil {
		return nil
	}
	return &matches
}

// compareGames исключает исходную игру и оставляет только совпадения по жанру или тегам.
func (service *catalog) compareGames(ctx context.Context, game *pb.Game) (*pb.Matches, error) {
	const query = "select id,data from games where id<>$1 order by id"
	rows, err := service.db.QueryContext(ctx, query, game.Id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := &pb.Matches{}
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
		score, reasons := domain.Score(game.Genre, candidate.Genre, game.Tags, candidate.Tags)
		if score == 0 {
			continue
		}
		match := &pb.Match{Game: candidate, Score: int32(score), Reasons: reasons}
		matches.Items = append(matches.Items, match)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// При одинаковых баллах сохраняем порядок по номеру игры.
	sort.SliceStable(matches.Items, func(i, j int) bool { return matches.Items[i].Score > matches.Items[j].Score })
	return matches, nil
}
