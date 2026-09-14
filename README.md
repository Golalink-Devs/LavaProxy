# LavaProxy

A simple proxy that allows users connection lavalink through different passwords

Verify password with extra API (Bearer authorization)

# Environment

```ini
AUTH_URL=""
AUTH_KEY=""
```

# Lavalink Configuration

```json
[
  {
    "name": "Node1",
    "host": "host",
    "port": 2333,
    "password": "lavalinkpassword",
    "secure": false
  },
  {
    "name": "Node2",
    "host": "host",
    "port": 2333,
    "password": "lavalinkpassword",
    "secure": false
  }
]
```

# Configuration

```json
{
    "port": 8080,
    "host": "0.0.0.0",
    "users": ["yourpassword1", "yourpassword2..."]
}
```

# How to connect

You can just use normal request but send to proxy, then it'll verify password and referral traffic to origin lavalink.