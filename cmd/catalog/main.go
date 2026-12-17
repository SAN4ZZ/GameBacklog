package main

import (
	"context"
	"log"
	"net"
	"net/http"

	pb "backlog/api"
	"backlog/internal/catalog"
	"backlog/internal/common"
	"backlog/internal/consumer"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// main запускает каталог. gRPC и чтение Kafka работают в фоне, HTTP принимает запросы сайта.
func main() {
	db := common.DB()
	cache := redis.NewClient(&redis.Options{Addr: "redis:6379"})
	service := catalog.New(db, cache)
	go serveGRPC(service)
	go consumer.Run(db)
	mux := http.NewServeMux()
	mux.Handle("/v1/", grpcGateway())
	mux.Handle("/", service.Routes())
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// serveGRPC открывает порт, по которому библиотека вызывает GetGame и FindSimilarGames.
func serveGRPC(service pb.CatalogServer) {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterCatalogServer(server, service)
	log.Fatal(server.Serve(listener))
}

// grpcGateway позволяет вызвать те же методы через HTTP по адресам /v1/.
func grpcGateway() http.Handler {
	gateway := runtime.NewServeMux()
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// Шлюз обращается к локальному серверу, настройки из DNS ему не нужны.
		grpc.WithDisableServiceConfig(),
	}
	err := pb.RegisterCatalogHandlerFromEndpoint(context.Background(), gateway, "localhost:50051", options)
	if err != nil {
		log.Fatal(err)
	}
	return gateway
}
