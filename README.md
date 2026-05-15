# Mini Key-Value Store

A persistent key-value store built from scratch in Go.

## Features
- **In-Memory Speed**: Uses `sync.Map` for fast concurrent access.
- **Persistence**: Implements a Write-Ahead Log (WAL) that appends every write operation to `data.log`.
- **Durability**: Replays the log on startup to restore the in-memory state.
- **TCP Server**: Listens on port `6379` for commands.
- **CLI Client**: Simple interactive client for testing.

## Project Structure
- `store/`: Core storage logic and WAL implementation.
- `server/`: TCP server implementation.
- `client/`: CLI client implementation.

## Commands Supported
- `SET <key> <value>`: Store a value.
- `GET <key>`: Retrieve a value.
- `DELETE <key>`: Remove a key.
- `QUIT`: Close the connection.

## Getting Started

### 1. Run the Server
```bash
go run server/server.go
```

### 2. Run the Client
```bash
go run client/client.go
```

### 3. Run Tests
```bash
go test ./store/...
```

## How it Works
1. **Writing**: When a `SET` or `DELETE` command is received, the server first writes the operation to the `data.log` file (WAL) and flushes it to disk. Only then is the in-memory `sync.Map` updated.
2. **Reading**: `GET` requests are served directly from the `sync.Map`.
3. **Startup**: When the server starts, it reads `data.log` from the beginning and reapplies each operation to the `sync.Map`, ensuring no data is lost between restarts.
