package library

import (
	"context"
	"net/http"
	"strconv"
	"time"

	pb "backlog/api"
)

// recommendations запрашивает общий список по gRPC и убирает игры из личной коллекции.
func (service *Service) recommendations(request *http.Request) (any, error) {
	gameID, err := strconv.ParseInt(request.URL.Query().Get("game_id"), 10, 64)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()
	matches, err := service.catalog.FindSimilarGames(ctx, &pb.ID{Id: gameID})
	if err != nil {
		return nil, err
	}
	return service.newGames(request.PathValue("id"), matches.Items)
}

// newGames оставляет до пяти игр в том порядке, в котором их прислал каталог.
func (service *Service) newGames(userID string, matches []*pb.Match) ([]*pb.Match, error) {
	const limit = 5

	result := []*pb.Match{}
	for _, match := range matches {
		alreadyAdded, err := service.hasGame(userID, match.Game.Id)
		if err != nil {
			return nil, err
		}
		if alreadyAdded {
			continue
		}
		result = append(result, match)
		if len(result) == limit {
			break
		}
	}
	return result, nil
}
