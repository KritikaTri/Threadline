## syntax=docker/dockerfile:1

FROM golang:1.22-bookworm AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -p 1 -o /streak-backend .

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /streak-backend /app/streak-backend

# HTTP API (port 3000) and WebSocket server (port 3001)
EXPOSE 3000 3001

ENTRYPOINT ["/app/streak-backend"]
