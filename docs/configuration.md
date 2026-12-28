# Configuration

Yore reads one YAML file, `/etc/yore.yaml`. Another file can be used with `--config`. Unknown fields are errors. Restart Yore after a change.

The InfluxDB token is not in the file, it comes from the `YORE_INFLUXDB_TOKEN` variable.

```yaml
influxdb:
  url: http://influxdb.example:8086
  org: home
  bucket: home_assistant

measurements:
  - {name: At home, type: time_in_state, entity: person.alex, state: home}
  - {name: TV turned on, type: count, entity: media_player.tv, state: "on"}
  - {name: Way to work, type: transition, entity: person.alex, from: home, to: Work, limit: 2h}
  - {name: Desk, type: usage, entity: sensor.desk_energy, unit: kWh}
  - {name: Server, type: energy, entity: sensor.ups_power}
  - {name: Workshop, type: usage, entity: sensor.workshop_energy, unit: kWh, minus: Server}
  - {name: Coldest outside, type: min, entity: sensor.outside_temperature, unit: °C}
  - name: Busiest server
    type: max
    source:
      bucket: servers
      measurement: cpu
      field: usage
    unit: "%"
```

| Option | Description |
|---|---|
| `listen` | Address and port, default `:8080`. |
| `database` | SQLite file, default `/data/yore.db`. |
| `schedule` | Time on the 1st when the last month is reported, default `09:00`. |
| `influxdb` | `url`, `org` and `bucket`. |
| `measurements` | What a report is made of, in the order it is shown. |
| `login_attempts` | Wrong passwords before an address is blocked, default `5`. `-1` means no limit. |
| `block_for` | How long the block lasts, default `1h`. A restart ends all blocks. |
| `trusted_proxies` | Addresses or networks of reverse proxies. |
| `log` | See [log](#log). |

## Measurements

Every measurement has a unique `name`, which also matches it with the month before, and a `type`:

| Type | Result | Options |
|---|---|---|
| `time_in_state` | How long the entity was in the state, and the longest session | `state`, `gap` |
| `count` | How many times the entity entered the state | `state` |
| `transition` | Trips from one state to another and how long they took | `from`, `to`, `limit` |
| `usage` | How much a counter grew | `unit` |
| `min`, `max` | The extreme value and when it was reached | `unit` |
| `average` | Average over time | `unit` |
| `energy` | The kWh of a power in watts. A value counts until the next one | |

A session is one stay in the state. A break no longer than `gap`, default `5m`, does not end it: it counts into the length of the session, but not into the time in the state.

`unit` is optional. Usage and energy in the same unit are also added up to a total.

A trip is made for a person in Home Assistant: from the zone `from`, through `not_home` only, to the zone `to`. One longer than `limit` does not count.

`minus` takes another result off a `usage`, for a meter that also counts something shown on its own. It is the `name` of a `usage` or `energy` in the same unit. What that one has no data for stays in.

The data comes from `entity`, as it is called in Home Assistant, or from `source`, for the series of any other application:

| Source | Description |
|---|---|
| `measurement`, `field` | Required. |
| `bucket` | Default `influxdb.bucket`. |
| `tags` | Tags the series must have. |

When several series match a source, their numbers written at the same moment are added up.

`time_in_state` can watch several things with `any`, which takes the place of `entity` and `state`. It counts the time at least one of them is in its state, so an overlap counts once:

```yaml
  - name: At a computer
    type: time_in_state
    any:
      - {entity: sensor.computer, state: online}
      - {entity: switch.laptop_lamp, state: "on"}
```

## Reports

A month is reported once, after it ends, and then does not change. A past month without a report gets one when you open it. The month in progress is shown as a preview, which is not saved.

After a change of the measurements use **Regenerate** to apply it to an old month. Yore asks first when the new report would lose a number the old one has. **Select months** does the same for several months of a year at once and asks after the others are done.

## Login

The first visit sets the password. Until then anybody who reaches the page can set it, so do it right after the installation.

A password has 8 to 72 characters. If you forget it, run `yore --reset-password` and set a new one. With Compose it is `docker compose exec yore yore --reset-password`.

A login ends after 45 days without use, and after 180 days at the latest.

Wrong passwords are forgotten `block_for` after the last one, a good login does not reset them. IPv6 addresses are blocked by their `/64` network.

Behind a reverse proxy set `trusted_proxies`, otherwise every visitor has the address of the proxy and one block stops them all.

## log

The container log always gets everything. This section also sends it to Grafana Loki, where a blocked address shows up as a warning.

```yaml
log:
  level: info
  loki:
    url: https://loki.example:3100/loki/api/v1/push
    basic_auth:
      username: loki
      password: secret
```

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`, default `info`. |
| `loki.url` | Push endpoint, `http` or `https`. Redirects are not followed. |
| `loki.timeout` | Time to wait for Loki, default `3s`. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.ca_file` | Certificate of a local CA. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. |
| `loki.labels` | Labels added to `job` and `host`. |

Each line has the labels `job=yore`, `host` and those of `loki.labels`.
