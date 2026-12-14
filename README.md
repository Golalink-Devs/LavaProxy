# LavaProxy

[![ci](https://github.com/Golalink-Devs/LavaProxy/actions/workflows/ci.yml/badge.svg)](https://github.com/Golalink-Devs/LavaProxy/actions/workflows/ci.yml)
[![go](https://img.shields.io/github/go-mod/go-version/Golalink-Devs/LavaProxy)](go.mod)

LavaProxy is a lightweight authenticating reverse proxy for [Lavalink](https://github.com/lavalink-devs/Lavalink). It lets each client connect to a single Lavalink node with its own token instead of sharing the node password.

Tokens are verified by [ProxyAuth](https://github.com/Golalink-Devs/ProxyAuth).

## How it works

```
Client ──(Authorization: <token>)──▶ LavaProxy ──▶ ProxyAuth  (verify token)
                                         │
                                         └──(Authorization: <node password>)──▶ Lavalink
```

1. The client sends a normal Lavalink request (REST or WebSocket) to LavaProxy, with its personal token in the `Authorization` header.
2. LavaProxy sends the token to ProxyAuth for verification.
3. If the token is valid, LavaProxy replaces the header with the Lavalink node password and forwards the request, including WebSocket upgrades.

| Situation | Response |
| --- | --- |
| `Authorization` header is missing or empty | `401 Unauthorized` |
| ProxyAuth rejects the token | `401 Unauthorized` |
| ProxyAuth is unreachable or returns an unexpected status | `502 Bad Gateway` |
| Token is valid | Forwarded to Lavalink |

Leading and trailing whitespace in client tokens is trimmed.

## Requirements

- Go 1.25 or later (only needed to build from source)
- A running [ProxyAuth](https://github.com/Golalink-Devs/ProxyAuth) instance
- A Lavalink node

## Configuration

LavaProxy reads its configuration from the working directory.

| File | Required | Purpose |
| --- | --- | --- |
| `.env` or environment variables | Yes | ProxyAuth connection |
| `lavalink.json` | Yes | Target Lavalink node |
| `config.json` | No | Listen address. Defaults to `0.0.0.0:2333` |

Example files are provided: `.env.example`, `lavalink.json.example`, and `config.json.example`.

### Environment variables

```ini
AUTH_API="http://127.0.0.1:8081/auth/verify"
AUTH_KEY="your-admin-key"
```

| Variable | Description |
| --- | --- |
| `AUTH_API` | Full URL of the ProxyAuth verification endpoint. |
| `AUTH_KEY` | Admin key sent as `X-Admin-Key`. It must match ProxyAuth's `ADMIN_KEY` exactly. |

Both variables are required; LavaProxy will not start without them. If a `.env` file is not found, the values are read from the system environment.

> [!IMPORTANT]
> Replace the example `AUTH_KEY` with a strong secret before deploying.

### `lavalink.json`

```json
{
  "name": "Node",
  "host": "localhost",
  "port": 2334,
  "password": "lavalinkpassword",
  "secure": false
}
```

| Field | Description |
| --- | --- |
| `name` | Display name used in logs. |
| `host` | Hostname or IP address of the Lavalink node. |
| `port` | Port the Lavalink node listens on (not the proxy port). |
| `password` | Lavalink node password. Clients never see this value. |
| `secure` | Set to `true` to connect to the node over HTTPS. |

### `config.json`

```json
{
  "port": 2333,
  "host": "0.0.0.0"
}
```

| Field | Default | Description |
| --- | --- | --- |
| `host` | `0.0.0.0` | Address the proxy listens on. |
| `port` | `2333` | Port the proxy listens on. |

If the file is missing or invalid, LavaProxy logs a notice and uses the defaults.

## Running

### From source

```sh
cp .env.example .env
cp lavalink.json.example lavalink.json
cp config.json.example config.json   # optional
go run ./cmd/proxy
```

To build a binary:

```sh
go build -o lavaproxy ./cmd/proxy
./lavaproxy
```

Prebuilt binaries are available on the [Releases](https://github.com/Golalink-Devs/LavaProxy/releases) page.

### Docker

See [README.Docker.md](README.Docker.md).

## Connecting a client

Configure your Lavalink client the same way you would for a direct connection, with two changes:

- **Host / port:** point to LavaProxy (for example `localhost:2333`) instead of the Lavalink node.
- **Password:** use your personal ProxyAuth token instead of the Lavalink node password.

No other client changes are needed.

## Troubleshooting

To check that ProxyAuth accepts a token, call the endpoint directly:

```sh
curl -i -X POST "$AUTH_API" \
  -H 'Content-Type: application/json' \
  -H "X-Admin-Key: $AUTH_KEY" \
  -d "{\"token\":\"$TEST_TOKEN\"}"
```

A valid token returns HTTP 200 with `{"success":true,"message":"Login success"}`. An invalid token, a missing admin key, or an empty body returns HTTP 401.

If **every** token is rejected, check that `AUTH_KEY` matches ProxyAuth's `ADMIN_KEY`.

## Development

```sh
go vet ./...
go test ./...
```

## License

See [LICENSE](LICENSE).
