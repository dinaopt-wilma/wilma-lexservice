FROM golang:1.26-alpine as build

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o lexservice .

FROM alpine:latest

ENV SERVICE_NAME=lexservice
ENV LOG_LEVEL=info

ENV RABBITMQ_URL=amqp://guest:guest@172.17.0.1:5672/
ENV RABBITMQ_QUEUE=lexservice.request

ENV CACHE_DEFAULT_EXPIRATION=5
ENV CACHE_CLEANUP_INTERVAL=10

ENV API_NAMES=wiktionary,udb,custom

ENV API_WIKTIONARY_BASE_URL=https://de.wiktionary.org/w/api.php
ENV API_WIKTIONARY_ENABLED=true
ENV API_WIKTIONARY_KEY=""

ENV API_UDB_BASE_URL=""
ENV API_UDB_ENABLED=true
ENV API_UDB_KEY=""

ENV API_CUSTOM_BASE_URL=""
ENV API_CUSTOM_ENABLED=true
ENV API_CUSTOM_KEY=""

WORKDIR /root

COPY --from=build /app/lexservice .
COPY --from=build /app/files/definitions.xlsx ./files/definitions.xlsx

CMD ["./lexservice"]
