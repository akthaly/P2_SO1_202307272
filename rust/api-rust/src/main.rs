use axum::{
    routing::post,
    Json,
    Router,
    http::StatusCode,
    response::IntoResponse,
};
use serde::{Deserialize, Serialize};
use std::net::SocketAddr;

// ======================================================================
// ESTRUCTURAS DE DATOS (Basadas en el Proto del proyecto )
// ======================================================================

#[derive(Serialize, Deserialize, Debug, Clone)]
struct Venta {
    categoria: i32,        // 1-4 según el enum [cite: 95-98]
    producto: String,      // Nombre del producto
    precio: f64,           // Precio (double en proto [cite: 90])
    cantidad_vendida: i32, // Cantidad (int32 en proto [cite: 91])
}

#[derive(Serialize)]
struct Respuesta {
    mensaje: String,
    venta_recibida: Venta,
}

// ======================================================================
// FUNCIÓN PRINCIPAL
// ======================================================================

#[tokio::main]
async fn main() {
    // Definimos la ruta /vender para recibir los datos de Locust
    let app = Router::new()
        .route("/vender", post(recibir_venta));

    let addr = SocketAddr::from(([0, 0, 0, 0], 3000));
    println!("API de Black Friday (Rust) corriendo en http://{}", addr);
    println!("Endpoint disponible: POST /vender");

    let listener = tokio::net::TcpListener::bind(&addr).await.unwrap();
    axum::serve(listener, app).await.unwrap();
}

// ======================================================================
// CONTROLADOR
// ======================================================================

async fn recibir_venta(Json(payload): Json<Venta>) -> impl IntoResponse {
    println!("\n--- Nueva Venta Recibida ---");
    println!("Categoría ID: {}", payload.categoria);
    println!("Producto: {}", payload.producto);
    println!("Precio: ${:.2}", payload.precio);
    println!("Cantidad: {}", payload.cantidad_vendida);

    let respuesta = Respuesta {
        mensaje: "Venta procesada por API Rust".to_string(),
        venta_recibida: payload.clone(),
    };

    let _ = reqwest::Client::new()
        // Esto es para probarlo localmente
        //.post("http://localhost:8080/venta")
        .post("http://api-go:8080/venta")
        .json(&payload)
        .send()
        .await;

    (StatusCode::OK, Json(respuesta))
}
