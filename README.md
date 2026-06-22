# GGCode gRPC Plugin Demo — Go

A reference implementation of a [ggcode](https://github.com/topcheer/ggcode) gRPC plugin written in Go.

## What It Provides

| Tool | Description |
|------|-------------|
| `timestamp` | Current time in ISO8601, Unix epoch, RFC1123, with optional timezone |
| `uuid` | Generate a random UUID v4 (optional uppercase) |

## Build

```bash
git clone https://github.com/topcheer/ggcode-plugin-demo-go.git
cd ggcode-plugin-demo-go

# Point to your local ggcode checkout (until a versioned release is published)
go mod edit -replace github.com/topcheer/ggcode=/path/to/ggcode
go mod tidy

go build -o ggcode-plugin-demo .
```

## Install

```bash
# Register in ggcode config
ggcode plugin install time-uuid-tools $(pwd)/ggcode-plugin-demo

# Verify
ggcode plugin list
```

Restart ggcode. The agent can now call `timestamp` and `uuid`.

## Config Equivalent

```yaml
plugins:
  - name: time-uuid-tools
    type: grpc
    command:
      - /path/to/ggcode-plugin-demo
```

## How It Works

```
User → ggcode agent → tool call → gRPC (Unix socket) → this plugin → result
```

The plugin runs as a **subprocess** managed by ggcode. Communication uses gRPC
via [HashiCorp go-plugin](https://github.com/hashicorp/go-plugin). The Go binary
and ggcode do **not** need matching versions.

## Uninstall

```bash
ggcode plugin uninstall time-uuid-tools
```

## License

MIT
