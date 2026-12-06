#!/bin/sh

set -e

rm -f /shared/**/*.sock
chgrp 10001 /shared/nginx_socket /shared/sshd_socket
chown -R 10003:10001 /shared/tor_state
chmod -R 2775 /shared