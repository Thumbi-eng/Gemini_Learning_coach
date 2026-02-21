# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o weather-app main.go

# Stage 2: Final Image
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/weather-app .
EXPOSE 50051
# CRITICAL: This must match the binary name above
CMD ["./weather-app"]