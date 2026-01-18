# WebSocket Poller

A WebSocket server that executes HTTP requests on a configurable polling interval and streams results back to connected clients.

## Features

- WebSocket-based command interface
- Configurable HTTP polling with custom intervals
- Support for any HTTP method (GET, POST, PUT, DELETE, etc.)
- Custom headers and request bodies
- Multiple concurrent polling tasks per client
- Start and stop polling tasks on demand

## Installation

### With Nix Flakes

Run directly without installing:
```bash
nix run github:danhab99/ws-poller
```

Install to your profile:
```bash
nix profile install github:danhab99/ws-poller
```

Or build locally:
```bash
nix build
./result/bin/ws-poller
```

### With Go

Build from source:
```bash
go build -o ws-poller
```

Install with Go:
```bash
go install
```

Or run directly:
```bash
go run .
```

The server starts on port 8080 by default.

## Protocol

The server accepts JSON commands over WebSocket at `ws://localhost:8080/ws`.

### Start Command

Begin polling an HTTP endpoint:

```json
{
  "command": "start",
  "id": "unique-task-id",
  "url": "https://api.example.com/endpoint",
  "method": "GET",
  "headers": {
    "Authorization": "Bearer token",
    "Content-Type": "application/json"
  },
  "body": "",
  "interval_ms": 5000
}
```

**Fields:**
- `command`: Must be "start"
- `id`: Unique identifier for this polling task
- `url`: HTTP endpoint to poll
- `method`: HTTP method (GET, POST, PUT, DELETE, etc.)
- `headers`: Map of HTTP headers (optional)
- `body`: Request body as string (optional)
- `interval_ms`: Polling interval in milliseconds

### Stop Command

Stop a running polling task:

```json
{
  "command": "stop",
  "id": "unique-task-id"
}
```

**Fields:**
- `command`: Must be "stop"
- `id`: ID of the task to stop

### Response Format

The server sends responses for each HTTP request:

```json
{
  "id": "unique-task-id",
  "status_code": 200,
  "headers": {
    "content-type": "application/json",
    "content-length": "256"
  },
  "body": "response body content",
  "error": ""
}
```

**Fields:**
- `id`: Task ID that generated this response
- `status_code`: HTTP status code
- `headers`: Response headers (first value only if multiple)
- `body`: Response body as string
- `error`: Error message if request failed (optional)

## Examples with websocat

Install websocat:
```bash
# Linux
wget https://github.com/vi/websocat/releases/download/v1.12.0/websocat.x86_64-unknown-linux-musl
chmod +x websocat.x86_64-unknown-linux-musl
sudo mv websocat.x86_64-unknown-linux-musl /usr/local/bin/websocat

# macOS
brew install websocat
```

### Example 1: Poll a JSON API every 3 seconds

Start the server:
```bash
./ws-poller
```

Connect and send commands:
```bash
websocat ws://localhost:8080/ws
```

Send this JSON (paste and press Enter):
```json
{"command":"start","id":"json-test","url":"https://jsonplaceholder.typicode.com/posts/1","method":"GET","headers":{},"body":"","interval_ms":3000}
```

You'll receive responses every 3 seconds. To stop:
```json
{"command":"stop","id":"json-test"}
```

### Example 2: Poll with POST request

```json
{"command":"start","id":"post-test","url":"https://jsonplaceholder.typicode.com/posts","method":"POST","headers":{"Content-Type":"application/json"},"body":"{\"title\":\"test\",\"body\":\"content\",\"userId\":1}","interval_ms":5000}
```

### Example 3: Multiple concurrent polling tasks

Start first task (polls every 2 seconds):
```json
{"command":"start","id":"task-1","url":"https://jsonplaceholder.typicode.com/users/1","method":"GET","headers":{},"body":"","interval_ms":2000}
```

Start second task (polls every 4 seconds):
```json
{"command":"start","id":"task-2","url":"https://jsonplaceholder.typicode.com/todos/1","method":"GET","headers":{},"body":"","interval_ms":4000}
```

Stop first task:
```json
{"command":"stop","id":"task-1"}
```

Stop second task:
```json
{"command":"stop","id":"task-2"}
```

### Example 4: Poll with custom headers

```json
{"command":"start","id":"auth-test","url":"https://api.github.com/user","method":"GET","headers":{"Authorization":"Bearer YOUR_TOKEN","User-Agent":"ws-poller"},"body":"","interval_ms":10000}
```

### Example 5: One-line testing

Start server and test in one go:
```bash
echo '{"command":"start","id":"quick-test","url":"https://httpbin.org/get","method":"GET","headers":{},"body":"","interval_ms":2000}' | websocat ws://localhost:8080/ws
```

## Notes

- All polling tasks automatically stop when the client disconnects
- Task IDs must be unique per client
- Starting a task with an existing ID does nothing
- No authentication or rate limiting is implemented
- Suitable for development and testing purposes only
