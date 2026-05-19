FROM golang:1.26 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service-catalog ./cmd/service-catalog

FROM alpine:3.18
COPY --from=builder /app/service-catalog /app/service-catalog
EXPOSE 5062 4042
ENTRYPOINT ["/app/service-catalog"]
