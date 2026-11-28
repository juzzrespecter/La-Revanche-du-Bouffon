FROM nginx:mainline

USER root
RUN rm -rf /etc/nginx/conf.d /usr/share/nginx/html /docker-entrypoint.d /docker-entrypoint.sh

RUN apt update && \
    apt install ssh socat -y --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

RUN set

RUN groupadd --gid ${GID:-10001} www \
    && useradd --uid ${UID:-100001} \
        --no-create-home \
        --shell /usr/bin/nologin \
        --system www

COPY --chown=root:root ./config/nginx/sshd_config /etc/sshd/sshd_config
COPY --chown=10001:10001 ./config/nginx/docker-entrypoint.sh /docker-entrypoint.sh
COPY --chown=root:root --chmod=0644 ./config/nginx/nginx.conf /etc/nginx/nginx.conf

RUN nginx -t -e stderr 

USER 10001:10001

ENTRYPOINT ["/usr/bin/tini", "--", "/docker-entrypoint.sh"]

