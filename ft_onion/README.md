# ft_onion

Implementación de una prueba de concepto de un hidden service que sirva una página estática a través de **tor**.

La estructura escogida es una red virtual de docker con tres, donde el primero actuará de end relay como puerta de entrada.

Los dos servicios ocultos de tor son el servidor de nginx y el servicio de ssh, cada uno en un contenedor distinto. El servicio ssh se incrusta como sidecar (comparte el mismo pid de namespace que nginx) y los archivos relevantes de acceso (la configuración de nginx y el sitio) son montados por volumen.

- https://spec.torproject.org

## Docker hardening
- Drop capabilities en compose

Runtime de todas las imágenes desplegables `rootless`.

* Bloque de hardening en compose:
Como bloque de configuración compartida eliminamos todas las capacidades de namespaces, eliminamos cualquier activación no prevista de puertos y entorno, seteamos los sistemas de archivo como `read_only` (las excepciones para cada servicio las montamos como volúmenes o `tmpfs`), y limitamos el número de procesos en ejecución.

Eliminamos toda capacidad de redes en el contenedor del servicio: el único punto de acceso es el `unit socket` abierto para tor.

## SSHd hardening
Cambiamos puerto por defecto para evitar probing automático.
Migramos de identificación por contraseña a clave pública.
Limitamos el acceso por usuario a uno controlado. También limitamos tiempo y número de accesos sin identificación y número de intentos para logging.

- https://medium.com/guayoyo/hardening-fortaleciendo-ssh-ab3270e06661

## torrc hardening
No necesitamos ningún punto de entrada para la red, ya que la conexión se establece por el circuito de relays, podemos cerrar todos puertos del nodo de entrada.

Establecemos la conexión con los servicios a través de **unix sockets**, no tenemos nada expuesto (por tanto nada que escanear), y podemos limitar el acceso por el sistema de permisos para archivos.

**fuentes**
- https://medium.com/@dax_dev/privilege-escalation-using-the-tor-control-protocol-b90ff8ef5d62
- https://manpages.debian.org/jessie/tor/torrc.5.en.html
- https://torlibrary.com/blog/running-a-tor-hidden-service-step-by-step

## Nginx hardening
Control de acceso a archivos sensibles / de configuración.

Hardening para **nginx.conf**:
- Eliminamos la exposición de versionado con `server_tokens off`.
- Añadimos cabeceras de seguridad **frame options**, **CSP**, **CTO** y **referrer policy**.
- Securizamos el acceso a archivos y directorios, limitando por verbos y por patrones de nombres para archivos de configuración.
- Ignoramos requerimientos `limit_req` y `limit_conn` debido a la propia arquitectura de tor (para el servicio todas las conexiones son 127.0.0.1).

Al recibir las conexiones como localhost desde el servicio de tor, perdemos el contexto de `cliente` y por tanto no podemos aplicar configuraciones para https, o limites de acceso por ip.
```bash
# Configuración a descartar.

add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;
limit_req zone=general burst=20 nodelay;
limit_conn conn_limit_per_ip 10;
```


**fuentes**
- https://12footsteps.medium.com/nginx-security-hardening-a-complete-guide-for-production-environments-9ceefce4fab0

---

**Q: ¿Cuál es la contraseña?**
A: La contraseña es bolognesa.