# ft_onion

Implementación de una prueba de concepto de un hidden service que sirva una página estática a través de **tor**.

La estructura escogida es una red virtual de docker con dos nodos, donde el primero actuará de end relay como puerta de entrada, y el segundo hosteará de forma aislada el servidor web y un servidor ssh.

https://spec.torproject.org

## Docker hardening
- Drop capabilities en compose

Runtime de todas las imágenes desplegables `rootless`.
Eliminamos toda capacidad de redes en el contenedor del servicio: el único punto de acceso es el `unit socket` abierto para tor.



## SSHd hardening
Cambiamos puerto por defecto para evitar probing automático.
Migramos de identificación por contraseña a clave pública.
Limitamos el acceso por usuario a uno controlado. También limitamos tiempo y número de accesos sin identificación y número de intentos para logging.



- https://medium.com/guayoyo/hardening-fortaleciendo-ssh-ab3270e06661

## torrc hardening
No necesitamos ningún punto de entrada para la red, ya que la conexión se establece por el circuito de relays, podemos cerrar todos puertos del nodo de entrada.

Establecemos la conexión con los servicios a través de **unix sockets**, no tenemos nada expuesto (por tanto nada que escanear), control de permisos de unix.



- https://medium.com/@dax_dev/privilege-escalation-using-the-tor-control-protocol-b90ff8ef5d62
- https://manpages.debian.org/jessie/tor/torrc.5.en.html
- https://torlibrary.com/blog/running-a-tor-hidden-service-step-by-step

## Nginx hardening
Cabeceras de seguridad
Versionado
Control de acceso a archivos sensibles / de configuración

Hardening para **nginx.conf**:
- Eliminamos la exposición de versionado con `server_tokens off`.
- Añadimos cabeceras de seguridad **frame options**, **CSP**, **CTO** y **referrer policy**.
- Securizamos el acceso a archivos y directorios, limitando por verbos y por patrones de nombres para archivos de configuración.
- Ignoramos requerimientos `limit_req` y `limit_conn` debido a la propia arquitectura de tor (para el servicio todas las conexiones son 127.0.0.1).


**fuentes**
- https://12footsteps.medium.com/nginx-security-hardening-a-complete-guide-for-production-environments-9ceefce4fab0


La contraseña es bolognesa.