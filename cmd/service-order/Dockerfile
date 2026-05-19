FROM golang:1.26 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service-order ./cmd/service-order

FROM alpine:3.18
COPY --from=builder /app/service-order /app/service-order
EXPOSE 5063 4043
ENTRYPOINT ["/app/service-order"]
