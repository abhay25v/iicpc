FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY leaderboard-service/go.* ./
COPY shared ../shared
RUN go mod download
COPY leaderboard-service . 
RUN CGO_ENABLED=0 GOOS=linux go build -o leaderboard-service ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/leaderboard-service .
EXPOSE 8083
CMD ["./leaderboard-service"]