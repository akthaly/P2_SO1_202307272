import random
from locust import HttpUser, task, between

class BlackFridayUser(HttpUser):
    # Agregamos la URL base de tu API Rust
    host = "http://localhost:3000" 
    wait_time = between(1, 5)

    @task
    def enviar_venta(self):
        # Categorías según el enum del proto: 
        # 1: Electronica, 2: Ropa, 3: Hogar, 4: Belleza [cite: 95-98]
        categoria = random.randint(1, 4)
        
        # Productos de ejemplo por categoría
        productos = {
            1: ["Laptop", "Smartphone", "Audifonos", "Tablet"],
            2: ["Camiseta", "Jeans", "Chaqueta", "Vestido"],
            3: ["Cafetera", "Lámpara", "Sillón", "Espejo"],
            4: ["Perfume", "Crema Facial", "Maquillaje", "Labial"]
        }

        venta = {
            "categoria": categoria,
            "producto": random.choice(productos[categoria]),
            "precio": round(random.uniform(5.0, 500.0), 2),
            "cantidad_vendida": random.randint(1, 10)
        }
        
        headers = {'Content-Type': 'application/json'}
        
        # Enviamos al endpoint /vender (que definiremos en Rust)
        self.client.post("/vender", json=venta, headers=headers)