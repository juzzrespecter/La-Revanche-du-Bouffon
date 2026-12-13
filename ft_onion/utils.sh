#!/bin/bash

set -euo pipefail

USAGE="""
usage: ./utils.sh [-h] [-g]

-h:     Extrae hostname del contenedor de tor
-g:     Genera host keys para el contenedor de sshd
-s:     Genera las claves para el acceso por ssh
-c:     Levanta un docker con torsocks instalado (prueba de ssh)
"""
TOR_CONTAINER=tor
SSH_HOST_KEYS_FOLDER=.keys/

compose_healthcheck() {
    if [ -z "$(docker compose ps -q --status=running)" ]; then
        echo -e "Compose is not running! exec 'docker compose up' and try again."
        exit 1
    fi
}

generate_keys() {
    mkdir -pv $SSH_HOST_KEYS_FOLDER
    ssh-keygen -q -t ed25519 -N '' -f "$SSH_HOST_KEYS_FOLDER"sshd_host_ed25519_key
    shred -u -z -v "$SSH_HOST_KEYS_FOLDER"sshd_host_ed25519_key.pub
}

generate_onion_ssh_keys() {
    ssh-keygen -t rsa -b 4096 -f .test/id_ed25519 -N "" -C "onion@hardening"
    chmod 600 .test/id_ed25519
    ssh-keygen -y -f .test/id_ed25519 > ./config/ssh/authorized_keys

    openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt -in .test/id_ed25519 -out .test/id_ed25519.enc
    shred -u -z -v .test/id_ed25519 .test/id_ed25519.pub

    decrypt="""
Desencripta:
    openssl enc -d -aes-256-cbc -iter 600000 -pbkdf2 -in id_ed25519.enc -out id_ed25519
    """
    echo -e "$decrypt"
}

usage() {
    echo -e "$USAGE" 1>&2
    exit 1
}

H= G= S= C=
while getopts "hgsc" cmd; do
    case $cmd in
        h)
            compose_healthcheck
            ONION="$(docker compose exec "$TOR_CONTAINER" \
                cat /var/lib/tor/onion-nginx/hostname)"
            SSH="$(docker compose exec "$TOR_CONTAINER" \
                cat /var/lib/tor/onion-ssh/hostname)"
            H="""
            NGINX:  hostname $ONION
            SSH:    hostname $SSH
            """
            ;;
        g)
            G=1
            ;;
        s)
            S=1
            ;;
        c) 
            # Entornos sin clientes tor instalados
            C=1
            ;;
        *)
            usage
            ;;
    esac
done
shift $((OPTIND - 1))

if [ -z "$H" ] && [ -z "$G" ] && [ -z "$S" ] && [ -z "$C" ]; then
    usage
fi

if [ ! -z "$H" ]; then
    echo -e "$H"
fi

if [ ! -z "$G" ]; then
    generate_keys
fi

if [ ! -z "$S" ]; then
    generate_onion_ssh_keys
fi

if [ ! -z "$C" ]; then 
    docker compose -f .test/docker-compose.testing.yml up -d
    docker compose -f .test/docker-compose.testing.yml exec -it tor-client bash
fi

exit 0