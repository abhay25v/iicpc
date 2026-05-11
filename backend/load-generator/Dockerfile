FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY load-generator/go.* ./
COPY shared ../shared
RUN go mod download
COPY load-generator . 
RUN CGO_ENABLED=0 GOOS=linux go build -o load-generator ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/load-generator .
EXPOSE 8081
CMD ["./load-generator"]