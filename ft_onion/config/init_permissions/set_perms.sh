#!/bin/sh

set -e

find /shared -name "*.sock" -delete
chgrp 10001 /shared/nginx_socket /shared/sshd_socket
chmod -R 2775 /shared

chown -R 10003:10001 /shared/tor_state
chmod 700 /shared/tor_state
find /shared/tor_state -type d -exec chmod 700 {} +
find /shared/tor_state -type f -exec chmod 600 {} +