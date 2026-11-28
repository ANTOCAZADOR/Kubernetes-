# Practica de kubernetes

En mi caso ya tengo configurado Docker Desktop, Ubuntu y WSL. Así que vamos a comenzar configurando el Docker para hacer esta actividad. 

Vamos a abrir Docker Desktop y haremos clic en el ícono del engranaje para ir a configuración, una vez ahí vamos a WSL integration y nos aseguraremos de que el interruptor de Ubuntu este activado. 

![imagen1](/Images/image1.png)

Después iremos a la pestaña de Kubernetes, marcamos Enable Kubernetes y hacemos clic en Apply y restar, esto tomara de uno a dos minutos en lo que el indicador de Kubernetes se ponga en verde.

![imagen2](/Images/image2.png)

Nos pedirá la instalación del cluster de Kubernetes después de darle apply, en ese caso la instalamos. 

![imagen3](/Images/image3.png)

Después al ponerse el indicador en verde podremos seguir trabajando. 

![imagen4](/Images/image4.png)

Ahora lo siguiente será crear nuestra carpeta para el proyecto, en mi caso se llamara k8s-go-demo, la creas con el comando 

```bash
mkdir nombre-carpeta
```

Dentro de esta carpeta crearemos los siguientes archivos: 

- deployment.yaml
- Dockerfile
- main.go
- service.yml

Básicamente lo que estamos creando es una pequeña aplicación en web en Go que posteriormente vamos a contenerizar con Docker y desplegar en Kubernetes

![imagen5](/Images/image5.png)

Después de tener todo construido ahora si compilamos el código de go dentro del contenedor 

```bash
docker build -t go-resiliente:v1 .
```

La primera vez tardara unos segundos mientras descarga golang:1.22-alpine, posteriormente ejecutamos docker images go-resiliente:v1 para confirmar que se creo correctamente 

![imagen6](/Images/image6.png)

Ahora vamos a hacer el despliegue en kubernetes con las cinco replicas y el balanceador, utilizando el siguiente comando 

```bash
kubectl apply -f deployment.yaml -f service.yaml
```

![imagen7](/Images/image7.png)

Posteriormente revisamos que los 5 pods estén corriendo y el servicio tenga la ip local, lo haremos con los siguientes comandos: 

```bash
kubectl get pods
```

```bash
kubectl get service go-web-service
```

![imagen8](/Images/image8.png)

Como podemos ver ahí estan nuestros cinco pods corriendo de manera adecuada. Ahora lo siguiente que haremos será probar el balanceador y la recuperación ante fallas. 

**Balanceo de carga**: Lanza seis peticiones seguidas y veremos el nombre del pod al final de cada línea, cambia entre las cinco replicas. Usaremos el siguiente comando: 

```bash
for i in {1..6}; do curl http://localhost; done
```

![imagen9](/Images/image9.png)

Ahora simulamos la caida de un pod: 

```bash
kubectl delete pod go-web-app-679cdfd756-999vd
```

```bash
kubectl get pods
```

El pod 999vd desaparece y Kubernetes levanta automáticamente un nuevo pod con otro sufijo y AGE de apenas unos segundos, manteniendo siempre las 5 réplicas activas.

![imagen10](/Images/image10.png)

Podemos matar dos pods y lanzar peticiones de inmediato para demostrar que el servicio no cae: 

```bash
kubectl delete pod go-web-app-679cdfd756-mpb9m go-web-app-679cdfd756-k4bjq && curl http://localhost:8080
```

![imagen11](/Images/image11.png)

curl responde al instante desde alguno de los pods sanos restantes mientras Kubernetes repone los dos eliminados en segundo plano. De esta manera finalizamos el pequeño ejemplo de como funciona kubernetes
