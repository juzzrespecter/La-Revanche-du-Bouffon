#!/bin/bash

rm -r /var/run/tor/sockets/onion-nginx.sock
exec nginx -g "daemon off;"