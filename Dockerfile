# Etapa de build
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /app/bin/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /app/bin/sink ./cmd/sink

# Imagen final
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /app/bin/api /usr/local/bin/api
COPY --from=builder /app/bin/sink /usr/local/bin/sink
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
