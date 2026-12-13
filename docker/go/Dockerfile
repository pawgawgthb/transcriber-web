FROM node:24-bookworm-slim AS node

FROM golang:1.27-bookworm

COPY --from=node /usr/local/ /usr/local/

RUN apt-get update \
    && apt-get install -y \
        curl \
        git \
        unzip \
        ca-certificates \
        xz-utils \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://laravel.com/install.sh -o /tmp/install.sh \
    && sh /tmp/install.sh \
    && install -m 0755 /root/.laravel/bin/laravel /usr/local/bin/laravel \
    && rm /tmp/install.sh

WORKDIR /app

EXPOSE 8000

CMD ["sleep", "infinity"]
