# LavaProxy

[![ci](https://github.com/Golalink-Devs/LavaProxy/actions/workflows/ci.yml/badge.svg)](https://github.com/Golalink-Devs/LavaProxy/actions/workflows/ci.yml)
[![go](https://img.shields.io/github/go-mod/go-version/Golalink-Devs/LavaProxy)](go.mod)

A simple proxy that allows users connection lavalink through different passwords

Verify client tokens with [ProxyAuth](https://github.com/Golalink-Devs/ProxyAuth).

# Environment

```ini
AUTH_URL="http://127.0.0.1:8081/auth/verify"
AUTH_KEY="your-admin-key"
```

`AUTH_URL` must be the full ProxyAuth endpoint. `AUTH_KEY` must match ProxyAuth's `ADMIN_KEY` exactly; change the example key before deployment. Configuration is checked at startup. An authentication service error returns HTTP 502; rejected credentials return HTTP 401. Client token whitespace is trimmed.

Verify the endpoint directly:

```sh
curl -i -X POST "$AUTH_URL" -H 'Content-Type: application/json' \
  -H "X-Admin-Key: $ADMIN_KEY" -d "{\"token\":\"$TEST_TOKEN\"}"
```

A valid token returns HTTP 200 with `{"message":"Login success","success":true}`. An invalid token, missing admin header, or empty body returns HTTP 401.

# Lavalink Configuration

```json
{
  "name": "Node",
  "host": "localhost",
  "port": 2334  // Real node port,
  "password": "lavalinkpassword",
  "secure": false
}
```

# Configuration

```json
{
    "port": 2333,
    "host": "0.0.0.0"
}
```

# How to connect

You can just use normal request but send to proxy, then it'll verify password and referral traffic to origin lavalink.