FROM nginx:mainline
ARG GID=10001
ARG UID=10001

USER root
RUN rm -rf /etc/nginx/conf.d /usr/share/nginx/html /docker-entrypoint.d /docker-entrypoint.sh

# Usuario para servicio nginx
RUN groupadd --gid ${GID:-10001} www \
    && useradd --uid ${UID:-10001} \
        -g ${GID:-10001} \
        --no-create-home \
        --shell /usr/bin/nologin \
        --system www

COPY --chown=root:root --chmod=0644 ./config/nginx/nginx.conf /etc/nginx/nginx.conf

COPY --chown=${UID:-10001}:${GID:-10001} ./config/nginx/site /var/www/html

COPY --chown=${UID:-10001}:${GID:-10001} --chmod=0500 ./config/nginx/entrypoint.sh /entrypoint.sh


USER ${UID}:${GID}

ENTRYPOINT ["/entrypoint.sh"]
