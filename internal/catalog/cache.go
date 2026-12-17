package catalog

import (
	"context"
	"encoding/json"
	"time"

	pb "backlog/api"

	"github.com/redis/go-redis/v9"
)

// Cache хранит результаты подбора похожих игр.
type Cache interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, any, time.Duration) *redis.StatusCmd
}

// cachedMatches возвращает nil и при промахе, и при сбое Redis. Каталог может работать без кэша.
func (service *Service) cachedMatches(ctx context.Context, key string) *pb.Matches {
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

// saveMatches сохраняет результат на минуту. Ошибка кэша не мешает вернуть готовые рекомендации.
func (service *Service) saveMatches(ctx context.Context, key string, matches *pb.Matches) {
	data, err := json.Marshal(matches)
	if err != nil {
		return
	}
	service.cache.Set(ctx, key, data, time.Minute)
}
