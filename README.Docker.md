# Running LavaProxy with Docker

The image does not include any configuration. Provide the environment variables and mount `lavalink.json` (and optionally `config.json`) at runtime. The container reads these files from `/`.

## Docker Compose

1. Create the configuration files:

   ```sh
   cp .env.example .env
   cp lavalink.json.example lavalink.json
   ```

2. Add the environment file and configuration mounts to the `server` service in `compose.yaml`:

   ```yaml
   services:
     server:
       build:
         context: .
         target: final
       ports:
         - 2333:2333
       env_file: .env
       volumes:
         - ./lavalink.json:/lavalink.json:ro
   ```

3. Build and start the proxy:

   ```sh
   docker compose up --build
   ```

LavaProxy is now available at `http://localhost:2333`.

> [!NOTE]
> Inside a container, `localhost` refers to the container itself. If Lavalink or ProxyAuth runs on the host machine, use `host.docker.internal` (Docker Desktop) or the host's IP address in `lavalink.json` and `AUTH_API`.

## Docker CLI

```sh
docker build -t lavaproxy .
docker run --rm -p 2333:2333 \
  --env-file .env \
  -v "$(pwd)/lavalink.json:/lavalink.json:ro" \
  lavaproxy
```

To change the listen address, also mount `config.json`:

```sh
-v "$(pwd)/config.json:/config.json:ro"
```

If you change the port, update the `-p` mapping to match.

## Building for another platform

If your server uses a different CPU architecture than your development machine (for example, building on an Apple Silicon Mac for an amd64 server), set the target platform:

```sh
docker build --platform=linux/amd64 -t lavaproxy .
```

Then tag and push the image to your registry:

```sh
docker tag lavaproxy registry.example.com/lavaproxy
docker push registry.example.com/lavaproxy
```

## References

- [Docker Compose file reference](https://docs.docker.com/go/compose-spec-reference/)
- [Docker's Go guide](https://docs.docker.com/language/golang/)
