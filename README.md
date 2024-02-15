# 🏎️ gCache — Redis-compatible In-Memory Key-Value Store

An ultra-fast, concurrent-safe in-memory key-value data store built from scratch in Go. It supports a TCP command parser mimicking the Redis protocol (RESP), active item eviction via TTL, and basic CLI interactions.

[![Go Version](https://img.shields.io/badge/go-1.20%2B-blue.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- **Concurrent Safety:** Uses Go's `sync.RWMutex` to handle high-concurrency read/write operations safely.
- **TTL Eviction:** Background goroutine sweeps expired cache entries at regular intervals.
- **Redis protocol compat:** Responds to TCP commands such as `PING`, `SET`, `GET`, `DEL`, and `KEYS`.
- **Lightweight Interactive Client:** Custom TCP terminal client to interact directly with the server.

## Architecture

```
                       ┌──────────────────────┐
                       │    gCache Client     │
                       └──────────┬───────────┘
                                  │ TCP (Port 6379)
                       ┌──────────▼───────────┐
                       │   TCP Connection     │
                       │       Handler        │
                       └──────────┬───────────┘
                                  │ Parse RESP Protocol
    ┌─────────────────────────────┼─────────────────────────────┐
    │ gCache Server               │                             │
    │                  ┌──────────▼───────────┐                 │
    │                  │  Mutex Map Container │                 │
    │                  │                      │                 │
    │                  └──────────▲───────────┘                 │
    │                             │                             │
    │                  ┌──────────┴───────────┐                 │
    │                  │  Eviction Goroutine  │                 │
    │                  │  (Sweeps expired Key)│                 │
    │                  └──────────────────────┘                 │
    └───────────────────────────────────────────────────────────┘
```

## Running the Server

Make sure Go is installed, then run:

```bash
go run main.go
# Server starts listening on port 6379
```

## Running the Interactive Client

In another terminal:

```bash
go run client/main.go
```

### Commands Example

```
gcache> PING
+PONG
gcache> SET name dagmawi EX 10
+OK
gcache> GET name
$7
dagmawi
gcache> KEYS
*1
$4
name
```

## License

MIT License.
