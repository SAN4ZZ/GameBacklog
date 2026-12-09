FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -o /catalog ./cmd/catalog && CGO_ENABLED=0 go build -o /library ./cmd/library
FROM debian:bookworm-slim
COPY --from=build /catalog /library /
