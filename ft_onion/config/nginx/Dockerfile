FROM nginx:mainline
ARG GID 10001
ARG UID 10001

USER root
RUN rm -rf /etc/nginx/conf.d /usr/share/nginx/html /docker-entrypoint.d /docker-entrypoint.sh

RUN apt update && \
    apt install openssh-server socat supervisor -y --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

# Usuario para servicio nginx
RUN groupadd --gid ${GID:-10001} www \
    && useradd --uid ${UID:-10001} \
        -g 10001 \
        --no-create-home \
        --shell /usr/bin/nologin \
        --system www

# Usuario para acceso a ssh
RUN groupadd onion && \
    useradd -g onion onion

COPY --chown=root:root ./config/nginx/sshd_config /etc/sshd/sshd_config
COPY --chown=root:root --chmod=0644 ./config/nginx/nginx.conf /etc/nginx/nginx.conf
COPY --chown=root:root ./config/nginx/supervisord.conf /etc/supervisor.d/supervisord.conf

COPY --chown=onion:onion --chmod=600 ./config/nginx/authorized_keys /home/onion/.ssh/authorized_keys
RUN chmod 700 /home/onion/.ssh

COPY --chown=10001:10001 ./config/nginx/site /var/www/html

RUN nginx -t -e stderr 

USER 10001:10001

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/usr/bin/supervisord", "-c", "/etc/supervisor.d/supervisord.conf"]
