FROM debian:trixie-slim
ARG GID=10001
ARG UID=10002

RUN apt update && \
    apt install openssh-server socat tini supervisor -y --no-install-recommends && \
    rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_* /etc/supervisor/* 

# Usuario para acceso a ssh
RUN groupadd --gid ${GID:-10001} onion && \
    useradd --uid ${UID:-10002} \
        -g ${GID:-10001} \
        -m onion

COPY --chown=onion:onion --chmod=0700 ./config/ssh/supervisord.conf /etc/supervisord/supervisord.conf
COPY --chown=root:root ./config/ssh/sshd_config /etc/sshd/sshd_config
COPY --chown=onion:onion --chmod=600 ./config/ssh/authorized_keys /home/onion/.ssh/authorized_keys
COPY --chown=onion:onion --chmod=600 ./.keys/sshd_host_ed25519_key /home/onion/.ssh/sshd_host_ed25519_key

RUN chmod 700 /home/onion/.ssh

USER ${UID}:${GID}
WORKDIR /home/onion

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/usr/bin/supervisord", "-c", "/etc/supervisord/supervisord.conf"]