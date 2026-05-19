FROM golang:1.26 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service-auth ./cmd/service-auth

FROM alpine:3.18
COPY --from=builder /app/service-auth /app/service-auth
EXPOSE 5061 4041
ENTRYPOINT ["/app/service-auth"]
