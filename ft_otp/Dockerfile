FROM golang:trixie AS build

WORKDIR /opt
RUN apt update && \
    apt install -y make --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

COPY . .

RUN make build
RUN make test

FROM debian:trixie-slim

RUN groupadd --gid=10001 otp && \
    useradd --uid=10001 -m -g otp otp

RUN apt-get update && \
    apt-get install -y oathtool xxd openssl --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

COPY --from=build /opt/bin/ft_otp /usr/bin/ft_otp
USER 10001
WORKDIR /home/otp

ENTRYPOINT ["ft_otp"]
CMD ["--help"]
