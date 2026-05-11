FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY telemetry-service/go.* ./
COPY shared ../shared
RUN go mod download
COPY telemetry-service . 
RUN CGO_ENABLED=0 GOOS=linux go build -o telemetry-service ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/telemetry-service .
EXPOSE 8082
CMD ["./telemetry-service"]