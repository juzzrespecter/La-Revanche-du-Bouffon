FROM debian:trixie-slim

RUN apt-get update && \
    apt-get install -y git --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /opt
RUN git clone https://github.com/radareorg/radare2.git r2 && \
    cd r2 && \
    ./sys/install.sh

RUN r2pm -U && \
    r2pm -ci r2ghidra

CMD ["/bin/bash", "-i"]