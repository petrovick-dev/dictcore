FROM golang:1.27.1-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dictcore ./cmd/dictcore

FROM golang:1.27.1-bookworm AS dev

WORKDIR /workspace
RUN go install github.com/go-delve/delve/cmd/dlv@v1.28.0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
EXPOSE 8080 40000
CMD ["go", "run", "./cmd/dictcore", "./config.json"]

FROM debian:bookworm-slim

COPY --from=build /out/dictcore /usr/local/bin/dictcore

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dictcore"]
