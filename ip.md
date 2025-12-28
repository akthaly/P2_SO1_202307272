# Manual de Operaciones: Actualización de IPs

**Uso:** Ejecutar este procedimiento cada vez que se inicien las instancias de AWS y cambien las direcciones IP públicas.

### Paso 0: Obtener Nuevas IPs
Desde la consola de AWS (EC2), anotar las dos nuevas direcciones:
* **IP_ZOT:** La dirección de la instancia que almacena las imágenes.
* **IP_CLUSTER:** La dirección de la instancia donde corre Kubernetes.

### Paso 1: Configurar PC Local (Docker)
1.  Abrir terminal local.
2.  Editar configuración de Docker:
    ```bash
    sudo nano /etc/docker/daemon.json
    ```
3.  Actualizar la IP en "insecure-registries":
    ```json
    {
      "insecure-registries" : ["NUEVA_IP_ZOT:5000"]
    }
    ```
4.  Reiniciar servicio Docker:
    ```bash
    sudo systemctl restart docker
    ```

### Paso 2: Actualizar Conexión SSH (Termius)
1.  En el cliente SSH, actualizar el campo **Address** del host **Zot** con la nueva `IP_ZOT`.
2.  Actualizar el campo **Address** del host **Cluster** con la nueva `IP_CLUSTER`.

### Paso 3: Reactivar Registro Zot
1.  Conectarse por SSH a la instancia **Zot**.
2.  Verificar estado del contenedor:
    ```bash
    sudo docker ps -a
    ```
3.  Si el contenedor existe (estado Exited):
    ```bash
    sudo docker start registry
    ```
4.  Si el contenedor NO existe:
    ```bash
    sudo docker run -d -p 5000:5000 --restart always --name registry registry:2
    ```

### Paso 4: Configurar Clúster Kubernetes (K3s)
1.  Conectarse por SSH a la instancia **Cluster**.
2.  Editar configuración de registros K3s:
    ```bash
    sudo nano /etc/rancher/k3s/registries.yaml
    ```
3.  Reemplazar la IP antigua por la `IP_ZOT` en ambas líneas:
    ```yaml
    mirrors:
      "NUEVA_IP_ZOT:5000":
        endpoint:
          - "http://NUEVA_IP_ZOT:5000"
    ```
4.  Reiniciar servicio K3s:
    ```bash
    sudo systemctl restart k3s
    ```
5.  Actualizar manifiesto de aplicaciones:
    ```bash
    nano apps.yaml
    ```
    * Reemplazar todas las ocurrencias de la IP antigua por la nueva `IP_ZOT`.
    * Guardar y salir.
6.  Aplicar cambios preliminares:
    ```bash
    sudo kubectl apply -f apps.yaml
    ```

### Paso 5: Reconstruir y Subir Imágenes
Ejecutar en la terminal **Local** (dentro de la carpeta del proyecto).

1.  Definir variable (opcional para facilitar comandos):
    ```bash
    export IP_ZOT=PON_AQUI_LA_NUEVA_IP
    ```

2.  Ejecutar comandos de construcción y subida:

    ```bash
    # Consumer
    cd consumer
    docker build -t $IP_ZOT:5000/consumer:v3 .
    docker push $IP_ZOT:5000/consumer:v3
    cd ..

    # Rust API
    docker build -t $IP_ZOT:5000/rust-api:v2 -f rust/api-rust/Dockerfile rust/api-rust/
    docker push $IP_ZOT:5000/rust-api:v2

    # Go API
    docker build -t $IP_ZOT:5000/go-api:v1 -f grpc/Dockerfile.api grpc/
    docker push $IP_ZOT:5000/go-api:v1

    # Go Server
    docker build -t $IP_ZOT:5000/go-server:v2 -f grpc/Dockerfile.server grpc/
    docker push $IP_ZOT:5000/go-server:v2
    ```

### Paso 6: Reinicio de Pods
1.  En la terminal del **Cluster**, forzar la recreación de los pods para descargar las imágenes nuevas:
    ```bash
    sudo kubectl delete pods --all
    ```
2.  Verificar estado (esperar a que todos estén en Running):
    ```bash
    sudo kubectl get pods
    ```

### Verificación Final
* Locust debe poder conectar a `http://IP_CLUSTER:30000`.
* Grafana debe cargar en `http://IP_CLUSTER:32000`.