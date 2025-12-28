use axum::{
    routing::post,
    Json,
    Router,
    http::StatusCode,
    response::IntoResponse,
};
use serde::{Deserialize, Serialize};
use std::net::SocketAddr;
use std::env;

// ======================================================================
// ESTRUCTURAS DE DATOS (Basadas en el Proto del proyecto )
// ======================================================================

#[derive(Serialize, Deserialize, Debug, Clone)]
struct Venta {
    categoria: i32,        // 1-4 según el enum 
    producto: String,      // Nombre del producto
    precio: f64,           // Precio (double en proto )
    cantidad_vendida: i32, // Cantidad (int32 en proto )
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
    let app = Router::new().route("/vender", post(recibir_venta));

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

    // Obtener la URL de la variable de entorno, o usar localhost por defecto
    let api_go_url = std::env::var("API_GO_URL")
        .unwrap_or_else(|_| "http://localhost:8080/venta".to_string());

    let respuesta_go = reqwest::Client::new()
        .post(&api_go_url) // Usamos la variable aquí
        .json(&payload)
        .send()
        .await;

    match respuesta_go {
        Ok(res) => println!("Respuesta de Go: {}", res.status()),
        Err(e) => println!("ERROR conectando con Go: {}", e),
    }

    (StatusCode::OK, Json(respuesta))
}
