package catalog

import (
	"context"
	"sort"

	pb "backlog/api"
	"backlog/domain"
)

// GetGame читает игру по номеру. Библиотека вызывает этот метод перед добавлением игры.
func (service *Service) GetGame(ctx context.Context, id *pb.ID) (*pb.Game, error) {
	data, err := service.gameCard(ctx, id.Id)
	if err != nil {
		return nil, err
	}
	return decodeGame(id.Id, data)
}

// FindSimilarGames сначала ищет готовый список в Redis, затем при необходимости вычисляет его.
func (service *Service) FindSimilarGames(ctx context.Context, id *pb.ID) (*pb.Matches, error) {
	game, err := service.GetGame(ctx, id)
	if err != nil {
		return nil, err
	}

	// При изменении каталога триггер из init.sql повышает версию. Старые ключи больше не читаются.
	version, err := service.revision(ctx)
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
	service.saveMatches(ctx, key, matches)
	return matches, nil
}

// compareGames исключает исходную игру и оставляет только совпадения по жанру или тегам.
func (service *Service) compareGames(ctx context.Context, game *pb.Game) (*pb.Matches, error) {
	candidates, err := service.otherGames(ctx, game.Id)
	if err != nil {
		return nil, err
	}
	matches := &pb.Matches{}
	for _, candidate := range candidates {
		score, reasons := domain.Score(game.Genre, candidate.Genre, game.Tags, candidate.Tags)
		if score == 0 {
			continue
		}
		match := &pb.Match{Game: candidate, Score: int32(score), Reasons: reasons}
		matches.Items = append(matches.Items, match)
	}

	// При одинаковых баллах сохраняем порядок по номеру игры.
	sort.SliceStable(matches.Items, func(i, j int) bool { return matches.Items[i].Score > matches.Items[j].Score })
	return matches, nil
}
