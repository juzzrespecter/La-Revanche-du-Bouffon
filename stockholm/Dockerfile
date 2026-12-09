FROM golang:1.28 AS build
RUN apt-get update && \
    apt-get install make


FROM debian:bullseye-slim

# crear usuario

RUN groupadd --gid=10001 stockholm &&\
    useradd --uid=10001 \
            --create-home \
            stockholm

USER stockholm

CMD ["/bin/bash", "-i"]