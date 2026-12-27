FROM golang:1.27.1-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dictcore ./cmd/dictcore

FROM debian:bookworm-slim

COPY --from=build /out/dictcore /usr/local/bin/dictcore

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dictcore"]
