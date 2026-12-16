FROM golang:1.28 AS build
RUN apt-get update && \
    apt-get install -y make --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /opt
COPY . .
RUN make build


FROM debian:trixie-slim

# crear usuario

RUN groupadd --gid=10001 stockholm &&\
    useradd --uid=10001 \
            --create-home \
            stockholm

COPY --from=build /opt/bin/stockholm /usr/bin/stockholm

USER stockholm
CMD ["/bin/bash", "-i"]