# Build static binary (modernc.org/sqlite is pure Go; CGO not required).
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
RUN mkdir -p /app/data
COPY --from=build /out/server /app/server
EXPOSE 50051
ENV SHIPMENT_GRPC_ADDR=:50051
ENV SHIPMENT_DB_DSN=file:/app/data/shipments.db
ENV SHIPMENT_LOG_FORMAT=json
CMD ["/app/server"]
