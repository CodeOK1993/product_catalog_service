package main

import (
	"context"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"

	"github.com/CodeOK1993/product_catalog_service/internal/services"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func main() {
	ctx := context.Background()

	projectID := getEnv("SPANNER_PROJECT_ID", "product-catalog")
	instanceID := getEnv("SPANNER_INSTANCE_ID", "product-catalog-instance")
	databaseID := getEnv("SPANNER_DATABASE_ID", "product-catalog-db")

	grpcPort := getEnv("GRPC_PORT", ":50051")

	container := services.NewContainer(ctx, projectID, instanceID, databaseID)
	defer container.SpannerClient.Close()

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, container.ProductHandler)

	log.Printf("gRPC server listening on %s", grpcPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
