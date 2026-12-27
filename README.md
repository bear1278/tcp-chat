# TCP Chat Server

A small multi-client chat server written in Go. It listens on a plain TCP port, so you can join from a terminal with `telnet`, `netcat`, or any other TCP client. Each connection gets a UUID from the server, messages are broadcast to the other connected clients, and newcomers see a short in-memory history of recent messages.

It also runs a tiny HTTP server for health checks and basic statistics.

## Features

- Multi-client chat over plain TCP
- Server-generated UUID for every connection
- Messages are broadcast to all other connected clients
- In-memory message history (50 user messages by default, configurable), replayed when a client connects
- Built-in commands: `/help`, `/users`, `/time`, `/quit`
- Optional limit on concurrent connections
- HTTP monitoring endpoints: `/health` and `/stats` on a configurable port
- Graceful shutdown on `Ctrl+C` / `SIGTERM`
- Only one external dependency (`github.com/google/uuid`)

## Installation and running

You'll need Go 1.25 or newer and a terminal TCP client such as `telnet` or `nc`/`ncat`.

Clone the repository and download dependencies:

```bash
git clone https://github.com/bear1278/tcp-chat.git
cd tcp-chat
go mod download
```

Run the server directly:

```bash
go run ./cmd/server
```

Or build a binary:

```bash
go build -o tcp-chat ./cmd/server
./tcp-chat
```

On Windows:

```powershell
go build -o tcp-chat.exe ./cmd/server
.\tcp-chat.exe
```

With default settings, the chat server listens on TCP port `8080` and the monitoring endpoints are available on port `8081`.

### Command-line flags

| Flag | Default | Description |
| --- | --- | --- |
| `-port` | `8080` | TCP port for chat clients |
| `-monitor-port` | `8081` | Port for the HTTP health and stats endpoints |
| `-max-connections` | `0` | Maximum number of concurrent clients (`0` means no limit) |
| `-message-history-size` | `50` | Number of recent user messages kept in history (values below `1` fall back to `50`) |

For example:

```bash
go run ./cmd/server -port 9090 -monitor-port 9091 -max-connections 100 -message-history-size 100
```

## Usage

### Connecting

Connect with `telnet` or netcat from two or more terminals:

```bash
telnet localhost 8080
```

```bash
nc localhost 8080
```

After connecting, you'll see something like:

```text
[14:02:11] *** Hello
[14:02:11] *** History:
```

There is no prompt or login step. Just type a message and press Enter.

Messages from other clients look like this:

```text
[14:02:31] <8c1f0a2e-6b7c-4d8e-af01-2c3d4e5f6071>: hi!
```

Your own messages aren't echoed back to you (only other clients receive them). Joining is silent; the server only announces when someone disconnects.

### Example session

Terminal 1 connects and sends a message:

```text
$ nc localhost 8080
[14:02:11] *** Hello
[14:02:11] *** History:
hello everyone
```

Terminal 2 connects afterwards and receives the history:

```text
$ nc localhost 8080
[14:02:24] *** Hello
[14:02:24] *** History:
[14:02:11] <c1c3c5c7-2a4b-4d5e-9f00-1b2c3d4e5f60>: hello everyone
```

When Terminal 2 sends `hi!`, Terminal 1 sees:

```text
[14:02:31] <8c1f0a2e-6b7c-4d8e-af01-2c3d4e5f6071>: hi!
```

### Commands

Commands are entered like normal messages:

| Command | What it does |
| --- | --- |
| `/help` | Shows the list of commands (visible only to you) |
| `/users` | Lists the UUIDs of connected clients (visible only to you) |
| `/time` | Replies with the server's current time as `HH:MM:SS` |
| `/quit` | Disconnects you; other clients receive a disconnect notice |

Anything else, including unknown slash commands, is broadcast to the other clients as a regular message.

Example command output:

```text
/help
[14:02:40] *** /users: list of users
/quit: disconnect
/help: display this help
/time: current time
```

```text
/time
[14:02:45] *** 14:02:45
```

### Health and stats endpoints

The HTTP monitoring server listens on port `8081` by default. Pass `-monitor-port` to use a different port; the examples below assume the default.

```bash
curl http://localhost:8081/health
```

```json
{"status":"healthy","active_connections":2,"uptime_seconds":143}
```

```bash
curl http://localhost:8081/stats
```

```json
{"active_connections":2,"total_messages_processed":37,"uptime_seconds":143,"error_count":0}
```

### Stopping the server

Press `Ctrl+C` in the server terminal. Connected clients are sent a `Server shutting down!` system message, and their connections are closed.

## Project structure

```text
cmd/server/          entry point
internal/app/        wires config, hub, TCP server, and HTTP monitoring together
internal/config/     command-line flag parsing and startup banner
internal/domain/     client/message models and message formatting
internal/hub/        client registry, broadcast loop, commands, shutdown
internal/history/    fixed-size in-memory message history
internal/server/     TCP listener and HTTP health/stats handlers
```

## Rough edges

A few things are still fairly basic in the current version:

- Everything is in memory. Restarting the server clears the message history.
- There are no nicknames, accounts, private messages, or chat rooms; clients are identified only by their UUID.
- Logs always go to stdout in the same format; there is no logging level configuration.
