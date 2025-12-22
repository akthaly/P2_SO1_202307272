package main

import (
	"encoding/json"
	"log"
	"net/http"

	pb "grpc/proto"
	"grpc/grpcclient"
)

type Venta struct {
	Categoria       int32   `json:"categoria"`
	Producto        string  `json:"producto"`
	Precio          float64 `json:"precio"`
	CantidadVendida int32   `json:"cantidad_vendida"`
}

func recibirVenta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var venta Venta
	if err := json.NewDecoder(r.Body).Decode(&venta); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req := &pb.ProductSaleRequest{
		Categoria:       pb.CategoriaProducto(venta.Categoria),
		ProductoId:      venta.Producto,
		Precio:          venta.Precio,
		CantidadVendida: venta.CantidadVendida,
	}

	resp, err := grpcclient.EnviarVenta(req)
	if err != nil {
		log.Println("Error gRPC:", err)
		http.Error(w, "Error enviando a gRPC", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	log.Println("Respuesta gRPC:", resp.Estado)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"estado":"ok"}`))
}

func main() {
	http.HandleFunc("/venta", recibirVenta)
	log.Println("API REST Go corriendo en :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
