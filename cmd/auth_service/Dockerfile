FROM golang:1.25-bookworm
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/auth_service ./cmd/auth_service
CMD ["/app/auth_service"]

# FROM golang:1.25-bookworm AS builder 
# WORKDIR /app
# COPY go.mod go.sum ./
# RUN go mod download 
# COPY . .
# RUN CGO_ENABLED=0 go build -o /app/cmd/auth_service/exe /app/cmd/auth_service


# FROM alpine:3.23

# WORKDIR /app

# COPY --from=builder /app/cmd/auth_service/exe /app

# ENV PROJECT_ROOT=/app

# CMD ["/app/exe"]