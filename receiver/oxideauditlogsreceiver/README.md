# Oxide Audit Logs Receiver

The `oxideauditlogs` receiver collects audit logs from the [Oxide API](https://docs.oxide.computer/api) and converts them to OpenTelemetry logs.

## Configuration

All configuration parameters are optional. If `endpoint` and `token` (or `auth`) are not provided, the receiver will attempt to read them from the environment using the defaults [defined in the Oxide SDK](https://github.com/oxidecomputer/oxide.go#authentication).

The receiver also accepts the standard [HTTP client settings](https://github.com/open-telemetry/opentelemetry-collector/blob/main/config/confighttp/README.md) (`tls`, `auth`, `proxy_url`, `headers`, and so on).

### Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `endpoint` | string | (from environment) | Oxide API host URL |
| `host` | string | | Deprecated: use `endpoint` |
| `token` | string | (from environment) | Authentication token for the Oxide API. Mutually exclusive with `auth` |
| `auth` | object | | An [authenticator extension](https://github.com/open-telemetry/opentelemetry-collector/blob/main/config/configauth/README.md) for Oxide API requests. Mutually exclusive with `token` |
| `tls` | object | | [TLS settings](https://github.com/open-telemetry/opentelemetry-collector/blob/main/config/confighttp/README.md) for Oxide API requests, e.g. `ca_file` or `insecure_skip_verify` |
| `initial_lookback` | duration | `1h` | How far back to query on the first scrape |
| `cursor_path` | string | (none) | Optional file path for persisting the pagination cursor across restarts |
| `page_size` | int | `500` | Number of audit log entries fetched per API request |
| `insecure_skip_verify` | bool | `false` | Deprecated: use `tls.insecure_skip_verify` |
| `collection_interval` | duration | `1m` | Interval between scrapes |
| `initial_delay` | duration | `1s` | Delay before the first scrape |
| `timeout` | duration | `0` (scrape), `600s` (HTTP) | Timeout for a single scrape, and for each HTTP request to the Oxide API. Setting it sets both. For the scrape, `0` means no timeout. |

### Example

```yaml
receivers:
  oxideauditlogs:
    initial_lookback: 24h
    collection_interval: 60s
    timeout: 60s
```

### Cold Start Performance

The initial scrape can be slow if `initial_lookback` is long and there are many audit log entries to fetch. To mitigate cold start times, use a shorter `initial_lookback`, or enable the persistent cursor using `cursor_path`.

### Internal Metrics

The receiver exposes metrics about its own operation via the collector's telemetry endpoint:

| Metric | Type | Description |
|--------|------|-------------|
| `oxide_audit_logs_receiver.scrape.count` | counter | Number of scrapes, labeled by `status` (success/failure) |
| `oxide_audit_logs_receiver.scrape.duration` | gauge | Duration of the most recent scrape (seconds) |
| `oxide_audit_logs_receiver.api_request.duration` | gauge | Duration of individual API page requests (seconds) |
