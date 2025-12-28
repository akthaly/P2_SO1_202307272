package main

import (
    "context"
    "encoding/json"
    "log"
    "net"
    "os"
    "time"

    pb "grpc/proto"
    "github.com/segmentio/kafka-go"
    "google.golang.org/grpc"
)

type server struct {
    pb.UnimplementedProductSaleServiceServer
}

// Estructura para el JSON que enviaremos a Kafka
type VentaMsg struct {
    Categoria       int32   `json:"categoria"`
    Producto        string  `json:"producto"`
    Precio          float64 `json:"precio"`
    CantidadVendida int32   `json:"cantidad_vendida"`
}

func (s *server) ProcesarVenta(ctx context.Context, req *pb.ProductSaleRequest) (*pb.ProductSaleResponse, error) {
    // 1. Log para debug
    log.Printf("Venta Recibida: %s - $%.2f", req.ProductoId, req.Precio)

    // 2. Preparar el mensaje JSON
    venta := VentaMsg{
        Categoria:       int32(req.Categoria),
        Producto:        req.ProductoId,
        Precio:          req.Precio,
        CantidadVendida: req.CantidadVendida,
    }

    mensajeBytes, err := json.Marshal(venta)
    if err != nil {
        log.Printf("Error creando JSON: %v", err)
        return &pb.ProductSaleResponse{Estado: "Error interno"}, err
    }

    // 3. Conexión a Kafka
    // Leemos la dirección de la variable de entorno (definida en el YAML)
    kafkaAddr := os.Getenv("KAFKA_ADDR")
    if kafkaAddr == "" {
        kafkaAddr = "kafka-service:9092"
    }

    // Escribimos el mensaje
    // NOTA: Para producción se usa un Writer global, pero para este proyecto
    // abrir una conexión por petición es más simple y suficiente.
    conn, err := kafka.DialLeader(context.Background(), "tcp", kafkaAddr, "ventas", 0)
    if err != nil {
        log.Printf("Error conectando a Kafka (%s): %v", kafkaAddr, err)
        // No fallamos la petición del cliente, pero logueamos el error grave
        return &pb.ProductSaleResponse{Estado: "Error guardando en Kafka"}, nil
    }
    defer conn.Close()

    // Enviar con timeout por seguridad
    conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
    _, err = conn.Write(mensajeBytes)
    if err != nil {
        log.Printf("Error escribiendo en Kafka: %v", err)
        return &pb.ProductSaleResponse{Estado: "Error escribiendo en Kafka"}, nil
    }

    log.Println("Enviado a Kafka correctamente")
    return &pb.ProductSaleResponse{Estado: "Venta procesada con exito"}, nil
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("Error: %v", err)
    }

    s := grpc.NewServer()
    pb.RegisterProductSaleServiceServer(s, &server{})

    log.Println("Servidor Black Friday gRPC listo en puerto 50051")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("Error: %v", err)
    }
}