FROM golang:1.26-alpine3.23

WORKDIR /app

COPY src/go.sum ./go.sum
COPY src/go.mod ./go.mod
RUN go get -d -v ./...
RUN go mod download

ENTRYPOINT ["go", "run", "cmd/scanner/main.go"]
