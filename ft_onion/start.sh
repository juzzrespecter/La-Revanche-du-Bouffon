#!/bin/bash

set -euo pipefail

./utils.sh -g -s
docker compose up --build -d
./utils.sh -h