FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY submission-service/go.* ./
COPY shared ../shared
RUN go mod download
COPY submission-service . 
RUN CGO_ENABLED=0 GOOS=linux go build -o submission-service ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/submission-service .
EXPOSE 8080
CMD ["./submission-service"]
