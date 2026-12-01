FROM golang:1.26 AS builder

WORKDIR /src

COPY go.work go.work.sum ./
COPY common/go.mod ./common/go.mod
COPY common/go.sum ./common/go.sum
COPY http/go.mod ./http/go.mod
COPY http/go.sum ./http/go.sum
COPY tg/go.mod ./tg/go.mod
COPY tg/go.sum ./tg/go.sum

RUN go mod download

ARG SERVICE=http

COPY . .

RUN CGO_ENABLED=0 go build -o /out/server ./${SERVICE}/cmd/main

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/server /usr/local/bin/server

EXPOSE 8000

CMD ["server"]
