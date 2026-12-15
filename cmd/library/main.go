package main

import (
	"log"
	"net/http"

	pb "backlog/api"
	"backlog/internal/common"
	"backlog/internal/publisher"
	"backlog/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Библиотека хранит записи в своей базе, а сведения об играх запрашивает у каталога.
type library struct {
	db      store.Pool
	catalog pb.CatalogClient
}

// main подключает каталог, запускает отправку событий в фоне и принимает HTTP-запросы.
func main() {
	db := common.DB()
	connection, err := grpc.NewClient("catalog:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// В Docker адрес известен. Не ждём дополнительный DNS-запрос за настройками gRPC.
		grpc.WithDisableServiceConfig(),
	)
	if err != nil {
		log.Fatal(err)
	}
	catalog := pb.NewCatalogClient(connection)
	go publisher.Run(db)
	log.Fatal(http.ListenAndServe(":8080", routes(db, catalog)))
}

// routes показывает, какая функция отвечает за каждый запрос к библиотеке.
func routes(db store.Pool, catalog pb.CatalogClient) http.Handler {
	service := &library{db: db, catalog: catalog}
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
