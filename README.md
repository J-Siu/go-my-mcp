# go-my-mcp

A MCP server provides SearXNG search and generic web page fetching.

Project can act as a framework to implement additional mcp tools.

## Tools

| Tool | Description | Input | Output |
| --- | --- | --- | --- |
| `web_search` | Web search using SearXNG backend | `query` (string) | `results[]` — `url`, `title`, `content`, `engine` |
| `web_fetch` | Fetch a web page by URL, following redirects | `url` (string, HTTP/HTTPS) | `content`, `url` (final), `status_code`, `content_type`, `redirect_count` |

Notes:

- `web_fetch` follows up to `RedirectMax` redirects (default 10) and times out after 15s. Every hop must be a plain `http`/`https` URL without embedded credentials; `redirect_count` reports how many hops were followed, and `url` is the final URL. `RedirectMax: 0` disables following — the 3xx response is returned as-is.
- `web_fetch` only accepts public destinations and rejects loopback, private, link-local, multicast, and other non-public addresses.
- Response body limits are configurable per tool: `FetchBodySizeMax` for `web_fetch`, `SearchBodySizeMax` for `web_search` (both default to 2 MiB).
- `web_search` requires a SearXNG instance with the JSON output format enabled.
- `web_search` times out after 15s. `SkipTlsVerify` is `false` by default and should remain disabled unless the SearXNG service uses an intentionally untrusted certificate.

## Requirements

- Go 1.27.4 or newer
- A reachable SearXNG instance (only for `web_search`)

## Build and Install

```sh
go build
```

```sh
go install
```

Docker: [docker_my_mcp](https://github.com/J-Siu/docker_my_mcp)

## Usage

```sh
go-my-mcp [command]
```

| Command | Description |
| --- | --- |
| `start`, `s` | Start the MCP server over HTTP |
| `config`, `c` | Show the effective configuration as JSON |
| `version`, `v` | Show the version |
| `help` | Help about any command |
| `completion` | Generate a shell completion script |

### Start the server

```sh
go-my-mcp start
```

The MCP endpoint is served at `/mcp` using the streamable HTTP transport:

```text
http://localhost:9000/mcp
```

The endpoint also accepts `/` and `/mcp/` as aliases for `/mcp`; query parameters are preserved.

Health endpoints are available outside MCP authentication:

```text
GET /healthz
GET /readyz
```

Both endpoints return `{"status":"ok"}` or `{"status":"ready"}`. Requests also receive an `X-Request-ID` response header and emit structured request logs.

## Configuration

### Precedence

Lowest to highest:

1. Built-in defaults
2. Config file
3. Environment variables
4. Command line flags

### Config File

`~/.config/go-my-mcp.json`

```json
{
  "ApiKey": "",
  "ListenAddress": ":9000",
  "SearXngUrl": "http://localhost:8080",
  "RedirectMax": 10,
  "FetchBodySizeMax": 2097152,
  "SearchBodySizeMax": 2097152,
  "SkipTlsVerify": false,
  "Debug": false
}
```

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `ApiKey` | string | *(empty)* | Shared secret clients must present; empty disables access control |
| `ListenAddress` | string | `:9000` | Address the HTTP server listens on |
| `SearXngUrl` | string | `http://localhost:8080` | Base URL of the SearXNG instance |
| `RedirectMax` | int | `10` | Max redirects followed by `web_fetch`; `0` disables following |
| `FetchBodySizeMax` | int | `2097152` (2 MiB) | `web_fetch` response body limit in bytes |
| `SearchBodySizeMax` | int | `2097152` (2 MiB) | `web_search` response body limit in bytes |
| `SkipTlsVerify` | bool | `false` | Skip TLS certificate verification for SearXNG (not recommended) |

`ApiKey` has no flag — it is read from the config file or the environment only, so it stays out of shell history and `ps` output. `config` always shows it as `<redacted>`.

`RedirectMax` must be `>= 0`; the body limits must be `> 0`. Out-of-range values are rejected at startup instead of silently misbehaving.
`ListenAddress` must include a valid host and port, and `SearXngUrl` must be an HTTP or HTTPS URL.

### Environment Variables

Prefix `GO_MY_MCP_`, upper-cased key name:

```sh
GO_MY_MCP_LISTENADDRESS=127.0.0.1:8080 GO_MY_MCP_SEARXNGURL=http://searxng.local go-my-mcp start
```

### Flags

These are persistent (root) flags, so they work with every sub command:

| Flag | Key | Default | Description |
| --- | --- | --- | --- |
| `-c`, `--config` | config file | `~/.config/go-my-mcp.json` | Config file path |
| `-d`, `--debug` | `Debug` | `false` | Debug logging |

### Access control

Set `ApiKey` (via `GO_MY_MCP_APIKEY` or the config file) to require a key on **every** request — the MCP handshake included, since the server is usually reachable over the network:

```sh
GO_MY_MCP_APIKEY=s3cr3t go-my-mcp start
```

Clients may present it either way:

```sh
curl -H "Authorization: Bearer s3cr3t"   ...   # standard bearer token
curl -H "X-API-Key: s3cr3t"              ...   # simpler, common for machine clients
```

Requests without a valid key get `401 Unauthorized` plus a `WWW-Authenticate: Bearer` challenge, and are logged at `WARN` with the remote address. The comparison is constant time. If `Authorization` is present but malformed (e.g. `Basic ...`), it is rejected rather than falling back to `X-API-Key`.

When `ApiKey` is empty the server requires nothing, so an existing setup keeps working. That also means an unset key is *not* a safe default for an exposed host — set one there.

## VS Code MCP Server Setup

Pick HTTP endpoint. Or create `$HOME/.copilot/mcp-config.json`:

```json
{
  "mcpServers": {
    "go-my-mcp": {
      "type": "http",
      "url": "http://localhost:9000/mcp"
    }
  }
}
```

With API key

```json
{
  "servers": {
    "go-my-mcp": {
      "type": "http",
      "url": "http://localhost:9000/mcp",
      "headers": { "Authorization": "Bearer s3cr3t" }
    }
  }
}
```

The server must be running before the client connects.

## Project layout

| Path | Purpose |
| --- | --- |
| [main.go](main.go) | Entry point, calls `cmd.Execute()` |
| [cmd/](cmd) | CLI commands: `root`, `start`, `config` |
| [conf/](conf) | Configuration type, viper wiring and shared helpers |
| [server/](server) | MCP server construction and HTTP transport and `Tool` interface |
| [tool/](tool) | Tool implementations (`searxng`, `webfetch`) |

## Adding Tool

1. New tool file can go in `tool` directory
2. Implement the `server.Tool` interface
   1. Create `Register(mcpServer *mcp.Server)` that can register the tool with `mcpServer`
   2. Create an `init()` function to add an instance to the `server.Tools` array

      ```go
      func init() { server.Tools.Add(New_Tool_Type) }
      ```
3. If tool specific configuration is required, create custom config struct. Then call `conf.Add()` in `init()`

    ```go
    func init() { conf.Add("ConfigName",&myConf) }
    ```

    Read `webfetch_tool.go` and `websearch_tool.go` as examples.

## License

MIT — see [LICENSE](LICENSE).

<!-- cspell:words APIKEY LISTENADDRESS SEARXNGURL websearch -->
