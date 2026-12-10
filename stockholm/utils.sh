#!/bin/bash
set -euo pipefail

usage="""
usage: ./utils [-g]

g:      Genera las claves públicas/privadas para el primer stage del ransom.
"""
print_usage_and_exit() {
    echo -e "$usage"
    exit 1
}

g=
while getopts "g" cmd; do
    case $cmd in
        g)
            g=1
            ;;
        *)
            print_usage_and_exit
            ;;
    esac
done
shift $((OPTIND-1))

if [ ! -z "$g" ]; then
    openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ./keys/pkey.pem
    openssl pkey -in ./keys/pkey.pem -pubout -out ./keys/publickey.pem
    msg="""
    Se han generado el par de claves en: ./keys, actualiza ./internal/utils/utils.go con la nueva clave pública.
    """
    echo -e "$msg"
    exit 0
fi
print_usage_and_exit