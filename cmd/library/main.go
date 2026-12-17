package main

import (
	"log"
	"net/http"

	pb "backlog/api"
	"backlog/internal/common"
	"backlog/internal/library"
	"backlog/internal/publisher"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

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
	service := library.New(db, catalog)
	go publisher.Run(db)
	log.Fatal(http.ListenAndServe(":8080", service.Routes()))
}
