# LavaProxy

A simple proxy that allows users connection lavalink through different passwords

LavaProxy authenticates each REST request and WebSocket handshake through an external API.

## Authenticate with ProxyAuth

Run [ProxyAuth](https://github.com/Golalink-Devs/ProxyAuth) and register each client's token through its `POST /admin/create` endpoint. Set the following in LavaProxy's `.env`:

```ini
AUTH_MODE=proxyauth
AUTH_URL=http://127.0.0.1:8081/auth/auth
```

This example uses `PORT=8081` in ProxyAuth and leaves LavaProxy on port `8080`. Use the full `/auth/auth` URL. Set each Lavalink client's password to its registered token and keep the upstream Lavalink password in `lavalink.json`.

LavaProxy sends the client's token as the raw `Authorization` header and accepts HTTP 200 with `{"status":"ok","code":"success"}`. ProxyAuth mode has no `AUTH_KEY` or LavaProxy-specific password format requirement. Use HTTPS for public client connections and keep the HTTP auth endpoint on loopback or a private network. All requests from a LavaProxy instance share ProxyAuth's per-IP rate limits.

## Authenticate with a custom JSON API

Leave `AUTH_MODE` unset to use the JSON API.

```ini
AUTH_URL=""
AUTH_KEY=""
```

LavaProxy requires passwords in the form `prefix:xxxxxxxxxx` with exactly 10 characters after the colon. It POSTs `{"authorization":"Bearer <AUTH_KEY>","password":"<client password>"}` and expects HTTP 200 with `{"success":true}`.

# Lavalink Configuration

```json
{
  "name": "Node",
  "host": "localhost",
  "port": 2333,
  "password": "lavalinkpassword",
  "secure": false
}
```

# Configuration

```json
{
    "port": 8080,
    "host": "0.0.0.0"
}
```

# How to connect

You can just use normal request but send to proxy, then it'll verify password and referral traffic to origin lavalink.
