FROM golang:1.26

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY server server/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=1 go build -o neopixels ./server

ENTRYPOINT ["/app/neopixels"]

CMD ["-host=0.0.0.0", "-port=5000"]
