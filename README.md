# kvekto

Tiny in-memory key-value server in Go implementing a subset of Redis 7 commands: `GET`, `SET`, `DEL`, `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST`.

## Quick Start
- Install dependencies: Ensure you have `go` 1.26+ or `docker` installed on your system.
- Run kvekto:
```shell
# go
go run ./cmd
# custom port
go run ./cmd -port 6380
# docker
docker compose up --build
```
- Connect with any TCP client:
```shell
nc localhost 1030
```

## Tests
```shell
go test -race ./...
go test -race -tags concurrent -count=1 ./...
```