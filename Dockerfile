FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/api /api
WORKDIR /app
COPY . .
EXPOSE 8080
ENTRYPOINT ["/api"]
