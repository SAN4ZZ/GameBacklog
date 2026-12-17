package catalog

import (
	"net/http"

	pb "backlog/api"
	"backlog/internal/common"
	"backlog/internal/store"
)

var _ pb.CatalogServer = (*Service)(nil)

// Service обслуживает и REST, и gRPC через один экземпляр каталога.
type Service struct {
	pb.UnimplementedCatalogServer
	db    store.Pool
	cache Cache
}

// New подключает PostgreSQL и кэш рекомендаций.
func New(db store.Pool, cache Cache) *Service {
	return &Service{db: db, cache: cache}
}

// Routes связывает REST-запросы с обработчиками каталога.
func (service *Service) Routes() http.Handler {
	mux := http.NewServeMux()
	common.Route(mux, "GET /games", service.listGames)
	common.Route(mux, "GET /games/{id}", service.getCard)
	common.Route(mux, "POST /games", service.createGame)
	common.Route(mux, "PATCH /games/{id}", service.editGame)
	common.Route(mux, "GET /games/{id}/stats", service.gameStats)
	return mux
}
