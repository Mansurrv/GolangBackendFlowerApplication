FROM golang:1.26 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/gateway ./cmd/gateway

FROM alpine:3.18
COPY --from=builder /app/gateway /app/gateway
EXPOSE 8080
ENTRYPOINT ["/app/gateway"]
