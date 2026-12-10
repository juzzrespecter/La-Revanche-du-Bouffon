ARG DISTRO=trixie
FROM debian:$DISTRO-slim
ARG GID=10001
ARG UID=10003

ARG DISTRO
ENV DISTRO=$DISTRO
RUN <<EOF
#!/bin/bash
set -euo pipefail

SUPPORTED_ARCHS=(amd64 arm64)

ARCH=$(dpkg --print-architecture)
if ! [[ ${SUPPORTED_ARCHS[*]} =~ "$ARCH" ]]
then
    echo "Not supported: $ARCH"
    exit 1
fi

apt update 
apt install apt-transport-https gnupg wget -y
EOF

COPY <<EOF /etc/apt/sources.list.d/tor.sources
Types: deb deb-src
URIs: https://deb.torproject.org/torproject.org/
Suites: ${DISTRO}
Components: main
Signed-By: /usr/share/keyrings/deb.torproject.org-keyring.gpg
EOF

RUN wget -qO- https://deb.torproject.org/torproject.org/A3C4F0F979CAA22CDBA8F512EE8CBC9E886DDD89.asc |\
    gpg --dearmor |\
    tee /usr/share/keyrings/deb.torproject.org-keyring.gpg >/dev/null
RUN apt-get update && \
    apt-get install tor deb.torproject.org-keyring -y && \
    apt-get autoremove -y && \
    apt-get purge gnupg wget -y && \
    rm -rf /var/lib/apt/lists/*

RUN groupadd -g ${GID:-10001} uptor && \
    useradd -g ${GID:-10001} -u ${UID:-10003} -M -s /usr/sbin/nologin uptor

COPY --chown=uptor:uptor config/tor/torrc /etc/tor/torrc

USER ${UID}:${GID}

CMD ["tor", "-f", "/etc/tor/torrc"]
