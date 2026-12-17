package library

import (
	"net/http"

	pb "backlog/api"
	"backlog/internal/common"
	"backlog/internal/store"
)

// Service хранит личные записи в PostgreSQL и запрашивает сведения об играх по gRPC.
type Service struct {
	db      store.Pool
	catalog pb.CatalogClient
}

// New подключает базу библиотеки и клиент каталога.
func New(db store.Pool, catalog pb.CatalogClient) *Service {
	return &Service{db: db, catalog: catalog}
}

// Routes связывает адреса библиотеки с обработчиками.
func (service *Service) Routes() http.Handler {
	mux := http.NewServeMux()
	common.Route(mux, "POST /users", service.createUser)
	common.Route(mux, "GET /users", service.listUsers)
	common.Route(mux, "GET /users/{id}", service.getUser)
	mux.HandleFunc("PUT /users/{id}/avatar", service.saveAvatar)
	mux.HandleFunc("GET /users/{id}/avatar", service.getAvatar)

	common.Route(mux, "GET /users/{id}/library", service.listEntries)
	common.Route(mux, "POST /users/{id}/library", service.addGame)
	common.Route(mux, "PATCH /users/{id}/library/{game}", service.updateGame)
	common.Route(mux, "DELETE /users/{id}/library/{game}", service.removeGame)
	common.Route(mux, "GET /users/{id}/stats", service.userStats)
	common.Route(mux, "GET /users/{id}/recommendations", service.recommendations)
	return mux
}
