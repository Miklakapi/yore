# Installation

Yore runs as a container. It is meant for a home network, so do not open it to the internet.

It needs InfluxDB 2 with the data to report, a token that can read it, and a [config file](configuration.md) with what to measure. Then start it with this Compose file:

```yaml
services:
  yore:
    image: ghcr.io/miklakapi/yore:latest
    hostname: my-server          # the host label in Loki
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      TZ: Europe/Warsaw          # where the months begin and end
      YORE_INFLUXDB_TOKEN: your-read-only-token
    volumes:
      - data:/data
      - /path/to/yore.yaml:/etc/yore.yaml:ro

volumes:
  data:
```

```bash
docker compose up -d
```

On TrueNAS paste it into **Apps → Discover Apps → ⋮ → Install via YAML**.

Open port 8080 and set the password right away, see [login](configuration.md#login).

Everything is kept in the volume, so back it up. The container does not run as root: a folder mounted in place of the volume, and the config file, have to be accessible to the user `65532`. On TrueNAS, for a dataset owned by `apps`, add `user: "568:568"` to the service instead.

## Update

```bash
docker compose pull && docker compose up -d
```
