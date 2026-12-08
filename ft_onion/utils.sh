#!/bin/bash

set -euo pipefail

USAGE="""
usage: ./utils.sh [-h] [-g]

-h:     Extrae hostname del contenedor de tor
-g:     Genera host keys para el contenedor de sshd
"""
TOR_CONTAINER=tor
SSH_HOST_KEYS_FOLDER=./config/secrets/

compose_healthcheck() {
    if [ -z $(docker compose ps -q --status=running) ]; then
        echo -e "Compose is not running! exec 'docker compose up' and try again."
        exit 1
    fi
}

generate_keys() {
    ssh-keygen -q -t ed25519 -N '' -f "$SSH_HOST_KEYS_FOLDER"ssh_host_ed25519_key
    shred "$SSH_HOST_KEYS_FOLDER"ssh_host_ed25519_key.pub
}

usage() {
    echo -e "$USAGE" 1>&2
    exit 1
}

H= G=
while getopts "hg" cmd; do
    case $cmd in
        h)
            compose_healthcheck
            ONION="$(docker compose exec "$TOR_CONTAINER" \
                cat /var/lib/tor/onion-nginx/hostname)"
            SSH="$(docker compose exec "$TOR_CONTAINER" \
                cat /var/lib/tor/onion-ssh/hostname)"
            H="""
            NGINX:  hostname $ONION\n
            SSH:    hostname $SSH\n
            """
            ;;
        g)
            G=1
            ;;
        *)
            usage
            ;;
    esac
done
shift $((OPTIND - 1))

if [ -z "$H" ] && [ -z "$G" ]; then
    usage
fi

if [ ! -z "$H" ]; then
    echo -e "$H"
fi

if [ ! -z "$G" ]; then
    generate_keys
fi

exit 0