package grpcclient

import (
	"context"
	"log"
	"os"
	"time"

	pb "grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func EnviarVenta(req *pb.ProductSaleRequest) (*pb.ProductSaleResponse, error) {
	serverAddr := os.Getenv("GRPC_SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = "localhost:50051"
	}

	conn, err := grpc.Dial(
		serverAddr, 
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	defer conn.Close()

	client := pb.NewProductSaleServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	return client.ProcesarVenta(ctx, req)
}