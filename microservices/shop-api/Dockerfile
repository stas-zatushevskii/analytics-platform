FROM golang:1.26-bookworm AS build

WORKDIR /src
COPY go.work go.work
COPY microservices/common microservices/common
COPY microservices/shop-api microservices/shop-api
WORKDIR /src/microservices/shop-api
RUN go build -o /out/shop-api ./cmd

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/shop-api /usr/local/bin/shop-api
COPY microservices/shop-api/shop-data ./shop-data
ENTRYPOINT ["shop-api"]
