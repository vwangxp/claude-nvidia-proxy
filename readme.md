# claude-nvidia-proxy (Go)

Go https://build.nvidia.com/explore/discover, register an account, and generate an API key.
NVIDIA provides several models, like moonshotai/kimi-k2.5, z-ai/glm4.7, z-ai/glm5 and minimaxai/minimax-m2.1
Then, configure the config.json file and run the program, ensuring it listens on port 3001.

Expose `POST /v1/messages` (Anthropic/Claude style), convert to OpenAI Chat Completions, and proxy to NVIDIA (configured via `config.json`).

## Project Structure

```
claude-nvidia-proxy/
├── go.mod
├── main.go              # Main entry point
├── config.json          # Configuration file
├── src/                 # Source code
│   ├── config.go
│   ├── converter.go
│   ├── handler.go
│   ├── types.go
│   ├── upstream.go
│   └── utils.go
└── tests/               # Test files
    ├── config_test.go
    ├── converter_test.go
    ├── handler_test.go
    └── utils_test.go
```

## Config

Edit `config.json`:

- `nvidia_url` default `https://integrate.api.nvidia.com/v1/chat/completions`
- `nvidia_key` required: used for upstream auth, sent as `Authorization: Bearer ...`
- `server_api_key` optional: inbound auth key, default `local`

Do not commit your real `nvidia_key`.

## Env (optional overrides)

- `CONFIG_PATH` default `config.json` (relative to project root)
- `PROVIDER_API_KEY` optional: overrides `nvidia_key` from config
- `UPSTREAM_URL` optional: overrides `nvidia_url` from config
- `SERVER_API_KEY` optional: overrides `server_api_key` from config; enable inbound auth; accepts `Authorization: Bearer ...` or `x-api-key: ...`
- `ADDR` default `:3001`
- `UPSTREAM_TIMEOUT_SECONDS` default `300`
- `LOG_BODY_MAX_CHARS` default `4096` (`0` disables body logging)
- `LOG_STREAM_TEXT_PREVIEW_CHARS` default `256` (`0` disables stream preview logging)

## Run

```bash
go run .
```

## Test

```bash
go test ./tests/...
```

## CLAUDE CODE

use zai/glm5 model
```bash
export ANTHROPIC_BASE_URL=http://localhost:3001
export ANTHROPIC_AUTH_TOKEN=nvapi-api-key
export ANTHROPIC_DEFAULT_HAIKU_MODEL=z-ai/glm5
export ANTHROPIC_DEFAULT_SONNET_MODEL=z-ai/glm5
export ANTHROPIC_DEFAULT_OPUS_MODEL=z-ai/glm5

claude
```

use moonshotai/kimi-k2.5 model
```
export ANTHROPIC_BASE_URL=http://localhost:3001
export ANTHROPIC_AUTH_TOKEN=nvapi-api-key
export ANTHROPIC_DEFAULT_HAIKU_MODEL=moonshotai/kimi-k2.5
export ANTHROPIC_DEFAULT_SONNET_MODEL=moonshotai/kimi-k2.5
export ANTHROPIC_DEFAULT_OPUS_MODEL=moonshotai/kimi-k2.5
```

use zai/glm4.7 model
```bash
export ANTHROPIC_BASE_URL=http://localhost:3001
export ANTHROPIC_AUTH_TOKEN=nvapi-api-key
export ANTHROPIC_DEFAULT_HAIKU_MODEL=z-ai/glm4.7
export ANTHROPIC_DEFAULT_SONNET_MODEL=z-ai/glm4.7
export ANTHROPIC_DEFAULT_OPUS_MODEL=z-ai/glm4.7

claude
```

use minimaxai/minimax-m2.1 model
```bash
export ANTHROPIC_BASE_URL=http://localhost:3001
export ANTHROPIC_AUTH_TOKEN=nvapi-api-key
export ANTHROPIC_DEFAULT_HAIKU_MODEL=minimaxai/minimax-m2.1
export ANTHROPIC_DEFAULT_SONNET_MODEL=minimaxai/minimax-m2.1
export ANTHROPIC_DEFAULT_OPUS_MODEL=minimaxai/minimax-m2.1

claude
```

## API

### POST /v1/messages

- Inbound auth:
  - If `SERVER_API_KEY` is set, you must send `Authorization: Bearer <SERVER_API_KEY>` (or `x-api-key: <SERVER_API_KEY>`).
- Upstream auth:
  - Always sends `Authorization: Bearer <nvidia_key>` to NVIDIA.

Example (non-stream):

```bash
curl -sS http://127.0.0.1:3001/v1/messages \
  -H 'Content-Type: application/json' \
  -d '{
    "model":"z-ai/glm4.7",
    "max_tokens":256,
    "messages":[{"role":"user","content":"hello"}]
  }'
```

Example (stream):

```bash
curl -N http://127.0.0.1:3001/v1/messages \
  -H 'Content-Type: application/json' \
  -d '{
    "model":"z-ai/glm4.7",
    "max_tokens":256,
    "stream":true,
    "messages":[{"role":"user","content":"hello"}]
  }'
```

## Build

This project uses only Go stdlib (no external deps).

### Quick Build (Windows)

```bash
build.bat
```

### Manual Build (Windows)

```bash
go build -trimpath -ldflags "-s -w -buildid=" -o proxy.exe ./cmd/proxy/main.go
```

### Cross-Platform Build

**Linux (amd64):**
```bash
mkdir -p dist
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -buildid=" -o dist/claude-nvidia-proxy_linux_amd64 .
```

**macOS (amd64):**
```bash
mkdir -p dist
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w -buildid=" -o dist/claude-nvidia-proxy_darwin_amd64 .
```

### Binary Size Optimization

| Method | Size Reduction | Notes |
|--------|----------------|-------|
| `-s -w` flags | ~20-30% | Strip debug info |
| UPX compression | ~50-70% | Requires UPX installation |

**Install UPX on Windows:**
Download from: https://upx.github.io/ (get `upx-4.x.x-win64.zip`)

Extract and add to PATH, then the build script will automatically compress the binary.

## Notes / Limitations

- Streaming conversion supports `delta.content` text and `delta.tool_calls` tool-use blocks; other Anthropic blocks are not fully implemented.
- Logs show forwarded request bodies; keep `LOG_BODY_MAX_CHARS` small and avoid secrets in prompts.
