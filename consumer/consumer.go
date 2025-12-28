package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "os/signal"
    "time"

    "github.com/segmentio/kafka-go"
    "github.com/redis/go-redis/v9"
)

type Venta struct {
    Categoria       int32   `json:"categoria"`
    Producto        string  `json:"producto"`
    Precio          float64 `json:"precio"`
    CantidadVendida int32   `json:"cantidad_vendida"`
}

func main() {
    // 1. Configuración
    kafkaAddr := os.Getenv("KAFKA_ADDR")
    if kafkaAddr == "" { kafkaAddr = "kafka-service:9092" }
    valkeyAddr := os.Getenv("VALKEY_ADDR")
    if valkeyAddr == "" { valkeyAddr = "valkey-service:6379" }

    log.Println("Iniciando Consumidor v3 (Full Analytics)...")

    rdb := redis.NewClient(&redis.Options{Addr: valkeyAddr})
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers: []string{kafkaAddr},
        Topic:   "ventas",
        GroupID: "consumidores-group",
    })
    defer r.Close()

    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
    defer cancel()

    log.Println("Esperando ventas...")

    for {
        m, err := r.ReadMessage(ctx)
        if err != nil { break }

        var venta Venta
        if err := json.Unmarshal(m.Value, &venta); err != nil {
            continue
        }

        // --- A. REGISTRO BÁSICO (Para depuración) ---
        // Guardamos cada venta individual con timestamp
        llave := fmt.Sprintf("venta:%s:%d", venta.Producto, time.Now().UnixNano())
        rdb.Set(ctx, llave, string(m.Value), 0)

        // --- B. ESTADÍSTICAS GLOBALES (Requerimiento PDF) ---
        
        // 1. Ranking de Productos Más Vendidos
        // Usamos un Sorted Set (ZSET). Redis ordena automáticamente por "score" (cantidad vendida).
        rdb.ZIncrBy(ctx, "ranking:global:ventas", float64(venta.CantidadVendida), venta.Producto)

        // 2. Rango de Precios (Más caro / Más barato)
        // Guardamos el producto con su precio como score.
        rdb.ZAdd(ctx, "ranking:global:precios", redis.Z{Score: venta.Precio, Member: venta.Producto})

        // --- C. ESTADÍSTICAS POR CATEGORÍA ---
        
        // 3. Total de reportes por categoría
        keyCatTotal := fmt.Sprintf("stats:categoria:%d:total", venta.Categoria)
        rdb.Incr(ctx, keyCatTotal)

        // 4. Promedio de precios (Suma total y Cantidad para calcular luego)
        keyCatSuma := fmt.Sprintf("stats:categoria:%d:suma_precio", venta.Categoria)
        rdb.IncrByFloat(ctx, keyCatSuma, venta.Precio)

        // --- D. SECCIÓN ESPECÍFICA CARNET (Terminación 2 -> ELECTRÓNICA) ---
        // Solo guardamos esto si la categoría es 1 (Electrónica)
        if venta.Categoria == 1 {
            // Ranking específico solo de Electrónica
            rdb.ZIncrBy(ctx, "ranking:categoria:1:ventas", float64(venta.CantidadVendida), venta.Producto)

            // Gráfica de Línea (Time Series) para un producto estrella (Ej: "Laptop")
            if venta.Producto == "Laptop" {
                keyTS := fmt.Sprintf("ts:Laptop:%d", time.Now().UnixMilli())
                rdb.Set(ctx, keyTS, venta.Precio, 0)
            }
        }

        log.Printf("Procesado: %s - $%.2f", venta.Producto, venta.Precio)
    }
}