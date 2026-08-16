FROM golang:alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod ./
COPY . .

RUN go get github.com/redis/go-redis/v9@v9.5.1 github.com/bradfitz/gomemcache/memcache
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o dragonfly-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates curl

WORKDIR /root/
COPY --from=builder /app/dragonfly-service .

EXPOSE 8080
CMD ["./dragonfly-service", "-mode=server"]
