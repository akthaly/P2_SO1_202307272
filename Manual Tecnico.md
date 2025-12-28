# Manual Técnico: Sistema Distribuido de Procesamiento de Ventas (Black Friday)

**Curso:** Sistemas Operativos 1
**Carnet:** 202307272

---

## 1. Introducción y Objetivos
El presente documento detalla la arquitectura, diseño e implementación de un sistema distribuido capaz de simular, procesar y visualizar transacciones de ventas masivas en un entorno de "Black Friday".

El objetivo principal es demostrar la orquestación eficiente de contenedores utilizando **Google Kubernetes Engine (simulado con K3s en AWS)**, asegurando alta disponibilidad, escalabilidad y consistencia de datos mediante el uso de microservicios políglotas (Rust y Go) y comunicación asíncrona.

## 2. Arquitectura del Sistema

El sistema sigue un patrón de **Arquitectura de Microservicios** orientada a eventos.

### 2.1 Diagrama de Flujo de Datos
El flujo de la información sigue el siguiente pipeline:

1.  **Origen:** `Locust` genera tráfico HTTP POST masivo.
2.  **Ingesta:** `Rust API` recibe la petición y escala horizontalmente.
3.  **Transporte:** `Go Client` transforma la data y la envía vía `gRPC`.
4.  **Encolado:** `Go Server` publica el mensaje en `Apache Kafka`.
5.  **Persistencia:** `Go Consumer` lee de Kafka y escribe en `Valkey (Redis)`.
6.  **Visualización:** `Grafana` lee de Valkey para mostrar métricas.

### 2.2 Componentes del Stack Tecnológico
* **Ingesta de Datos:** Rust (Actix-Web) por su alto rendimiento y manejo seguro de memoria.
* **Procesamiento Intermedio:** Go (Golang) utilizando **gRPC** para minimizar latencia en comunicación interna entre microservicios.
* **Cola de Mensajería:** **Apache Kafka** para desacoplar la ingesta del procesamiento y manejar picos de carga sin perder datos.
* **Base de Datos:** **Valkey** (Fork de Redis) configurada en memoria para lecturas/escrituras de ultra-baja latencia.
* **Orquestación:** Kubernetes (K3s) para gestión del ciclo de vida de los contenedores.
* **Registro de Artefactos:** **Zot Registry** para almacenamiento privado de imágenes Docker.
* **Observabilidad:** **Grafana** para visualización de métricas de negocio en tiempo real.

---

## 3. Explicación Detallada de Microservicios

### 3.1 API Gateway (Rust)
* **Función:** Punto de entrada único del sistema. Recibe JSONs masivos desde Locust.
* **Implementación:** Desarrollado con el framework `Actix-web`.
* **Lógica:** Valida la estructura del JSON entrante. Si es válido, realiza una petición HTTP asíncrona al servicio interno de Go.
* **Escalabilidad (HPA):** Este componente es crítico, por lo que se configuró con **Horizontal Pod Autoscaler**.
    * *Regla:* Si el uso de CPU supera el **30%**, Kubernetes inicia nuevas réplicas (pods) hasta un máximo de 3.

### 3.2 Sistema de Procesamiento (Go + gRPC)
Se dividió en dos servicios para modularidad y rendimiento:
1.  **Go Client (API Intermedia):** Actúa como adaptador. Recibe la petición HTTP de Rust y la transforma en un mensaje binario **Protobuf**.
2.  **Go Server (Writer):** Recibe el mensaje Protobuf vía **gRPC**.
    * *Decisión Técnica:* El uso de gRPC reduce el tamaño del payload y el tiempo de serialización comparado con REST/JSON tradicional.
    * *Acción Final:* Publica el mensaje en el tópico `ventas` de Kafka.

### 3.3 Consumidor (Go)
* **Lógica:** Servicio `Daemon` que corre en un bucle infinito escuchando el tópico de Kafka.
* **Persistencia en Valkey:** Utiliza comandos de Redis optimizados para estructuras de datos:
    * `INCRBY`: Para contadores atómicos (Total de ventas).
    * `ZADD`: Para "Sorted Sets" (Rankings de productos más vendidos).
    * `RPUSH/LPOP`: Para listas de logs temporales.

---

## 4. Infraestructura en Kubernetes (Despliegue)

La infraestructura se define declarativamente en el archivo `apps.yaml`. A continuación se explican las configuraciones clave:

### 4.1 Estrategia de Exposición (Networking)
Se utilizó **NodePort** para garantizar acceso externo estable en el entorno AWS EC2.
* **Puerto 30000:** Expone la API de Rust (`api-rust-public`).
* **Puerto 32000:** Expone la interfaz gráfica de Grafana.
* **ClusterIP:** El resto de servicios (Kafka, Redis, gRPC) usan IPs internas, inaccesibles desde internet por seguridad.

### 4.2 Configuración de Recursos (Resource Quotas)
Para habilitar el autoescalado (HPA), fue obligatorio definir límites en el deployment de Rust:
```yaml
resources:
  requests:
    cpu: "100m"  # Reserva mínima garantizada
  limits:
    cpu: "200m"  # Límite duro antes de considerar throttling
```

### 4.3 Persistencia y Alta Disponibilidad

Valkey (Redis): Se configuraron replicas: 2 en el Deployment. Esto asegura que si un nodo cae, existe una réplica inmediata disponible, cumpliendo con los requisitos de persistencia de datos.

## 5. Pruebas de Carga y Rendimiento
### 5.1 Herramienta: Locust
Se configuró un script en Python (locustfile.py) que genera tráfico sintético simulando el comportamiento de usuarios reales.

Endpoint: POST / (o ruta configurada en Rust).

Payload: Objeto JSON con region, producto, cantidad, etc.

### 5.2 Resultados Observados
Latencia: Se mantuvo estable bajo carga media gracias al desacople asíncrono de Kafka (Buffer).

Escalado: Se verificó mediante kubectl get hpa que, al aumentar los usuarios concurrentes en Locust, el número de réplicas de api-rust aumentó automáticamente de 1 a 3 para manejar la demanda de CPU.

## 6. Guía de Operaciones (Mantenimiento)
Debido a la naturaleza dinámica de las IPs en AWS (al detener/iniciar instancias), se debe seguir este protocolo de actualización:

### 6.1 Actualización de IPs en el Clúster
Obtener la nueva IP Pública de la instancia EC2 desde la consola de AWS.

Actualizar el archivo /etc/rancher/k3s/registries.yaml para apuntar al registro Zot con la nueva IP.

Reiniciar K3s: sudo systemctl restart k3s.

### 6.2 Redespliegue de Servicios (CI/CD Manual)
Si se cambia el código fuente, ejecutar los siguientes pasos:

Construir imagen: docker build -t [IP_ZOT]:5000/nombre:tag .

Subir a Zot: docker push [IP_ZOT]:5000/nombre:tag

Reiniciar pods: kubectl delete pods --all (Kubernetes descargará la imagen más reciente automáticamente debido a la política Always en el imagePullPolicy).

## 7. Conclusiones
El proyecto cumple con éxito los objetivos de una arquitectura nativa de nube:

Resiliencia: El sistema soporta fallos en componentes individuales sin detener el servicio completo.

Escalabilidad: La capa de entrada escala elásticamente según la demanda real.
