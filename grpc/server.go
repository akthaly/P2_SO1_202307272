package main

import (
	"context"
	"log"
	"net"

	pb "grpc/proto" // Asegúrate que esta ruta coincida
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedProductSaleServiceServer
}

func (s *server) ProcesarVenta(ctx context.Context, req *pb.ProductSaleRequest) (*pb.ProductSaleResponse, error) {
	log.Printf(
		"Venta: Categoria=%s Producto=%s Precio=%.2f Cantidad=%d",
		req.Categoria.String(),
		req.ProductoId,
		req.Precio,
		req.CantidadVendida,
	)

	// AQUÍ irá el producer Kafka
	return &pb.ProductSaleResponse{Estado: "Venta procesada con exito"}, nil
}


func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterProductSaleServiceServer(s, &server{})

	log.Println("Servidor Black Friday gRPC en puerto 50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Error: %v", err)
	}
}