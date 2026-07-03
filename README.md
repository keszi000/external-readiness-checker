# external-readiness-checker

`external-readiness-checker` is a small Kubernetes sidecar that adds external HTTP dependency checks to an existing application pod. It does not modify, proxy, or restart the original application. Instead, it exposes its own `/livez` and `/readyz` endpoints so Kubernetes can combine the application container readiness with this sidecar container readiness.

Source: `github.com/keszi000/external-readiness-checker`
Image: `docker.io/keszi000/external-readiness-checker`

## Why a sidecar

Kubernetes treats a pod as ready only when every container with a readiness probe is ready. That makes a sidecar a good place for additional external readiness conditions: if Google Geocoding, GeoServer, or another required HTTP dependency becomes unhealthy, this sidecar can become `NotReady`, which makes the pod `NotReady` without restarting the application container.

The `/readyz` endpoint reads cached state from background health check goroutines. It never calls external targets directly during a probe request, so frequent Kubernetes probes do not amplify traffic to external services or block on slow dependencies.

## Endpoints

`GET /livez` returns `200 OK` when the process is alive:

```json
{"alive":true}
```

`GET /readyz` returns `200 OK` when all required targets are healthy and `503 Service Unavailable` when any required target is unhealthy. Responses always include explicit reasons and per-target state.

## Configuration

Start the binary with a YAML config file:

```sh
external-readiness-checker --config=/config/config.yaml
```

Minimal target:

```yaml
server:
  listen: ":9090"
  mode: "release"

logging:
  format: "json"
  level: "info"
  logTargetSuccess: false
  logTargetFailure: true
  logTargetStateChanges: true
  logReadinessRequests: false

targets:
  - name: "example"
    type: "http"
    url: "https://example.com/health"
    method: "GET"
    interval: "30s"
    timeout: "3s"
    required: true
    failureThreshold: 1
    successThreshold: 1
    initialHealthy: false
    expectedStatus:
      - 200
    headers:
      User-Agent: "external-readiness-checker"
    middleware:
      - name: "status-code"
```

Target defaults:

| Field | Default |
| --- | --- |
| `method` | `GET` |
| `interval` | `30s` |
| `timeout` | `3s` |
| `required` | `true` |
| `failureThreshold` | `1` |
| `successThreshold` | `1` |
| `initialHealthy` | `false` |

`required: false` targets still appear in `/readyz` and logs, but they do not make the sidecar `NotReady`.

## Environment variables

Environment variables are expanded in the YAML text before parsing:

| Syntax | Behavior |
| --- | --- |
| `${VAR}` | Replaced with the value, or an empty string when unset |
| `${VAR:-default}` | Replaced with the value, or `default` when unset or empty |
| `${VAR:?message}` | Replaced with the value, or config loading fails with `message` |

The expanded config is never logged because it may contain secrets.

## Middleware

Checks are configured with a registry-based middleware chain. Each middleware either passes or fails with a clear reason.

Supported middleware:

| Name | Purpose |
| --- | --- |
| `status-code` | Requires the HTTP status code to be listed in `expectedStatus` |
| `json-field` | Requires a JSON dot-path field to equal a configured value |
| `json-array-min-length` | Requires a JSON dot-path field to be an array with a minimum length |
| `body-contains` | Requires the response body to contain a substring |

### Google Geocoding

```yaml
targets:
  - name: "google-geocode"
    type: "http"
    url: "https://maps.googleapis.com/maps/api/geocode/json?address=${GEOCODE_PROBE_ADDRESS:-Budapest%2C%20Hungary}&key=${GOOGLE_API_KEY:?GOOGLE_API_KEY is required}"
    method: "GET"
    interval: "60s"
    timeout: "3s"
    required: true
    failureThreshold: 2
    successThreshold: 1
    expectedStatus:
      - 200
    middleware:
      - name: "status-code"
      - name: "json-field"
        config:
          path: "status"
          equals: "OK"
      - name: "json-array-min-length"
        config:
          path: "results"
          min: 1
```

This treats `OK` as healthy. Status values such as `ZERO_RESULTS`, `OVER_QUERY_LIMIT`, `OVER_DAILY_LIMIT`, `REQUEST_DENIED`, `INVALID_REQUEST`, and `UNKNOWN_ERROR` are unhealthy because the `json-field` middleware reports the actual returned status.

### GeoServer

```yaml
targets:
  - name: "geoserver"
    type: "http"
    url: "https://geoserver.example.com/geoserver/rest/about/version.xml"
    method: "GET"
    interval: "30s"
    timeout: "3s"
    required: true
    expectedStatus:
      - 200
    middleware:
      - name: "status-code"
      - name: "body-contains"
        config:
          value: "GeoServer"
```

## Logging

Logs are single-line JSON objects. Target failures and target state changes include explicit reasons. Readiness requests are not logged by default because Kubernetes may call `/readyz` frequently.

Example failure:

```json
{"event":"target_check_failed","healthy":false,"latencyMs":184,"level":"warn","method":"GET","reason":"json field status expected OK, got REQUEST_DENIED","statusCode":200,"target":"google-geocode","ts":"2026-07-02T10:23:01.008Z","url":"https://maps.googleapis.com/maps/api/geocode/json?address=Budapest&key=***"}
```

Sensitive URL query parameters are masked at minimum for `key`, `api_key`, `apikey`, `token`, `access_token`, `client_secret`, `password`, and `secret`. Sensitive headers are masked at minimum for `Authorization`, `Proxy-Authorization`, `Cookie`, `Set-Cookie`, `X-API-Key`, and `X-Auth-Token`.

## Docker

Pull the published image:

```sh
docker pull docker.io/keszi000/external-readiness-checker:latest
```

Build locally:

```sh
docker build -t external-readiness-checker:local .
```

Run locally:

```sh
docker run --rm -p 9090:9090 \
  -e GOOGLE_API_KEY=replace-me \
  -v "$PWD/examples:/config:ro" \
  docker.io/keszi000/external-readiness-checker:latest --config=/config/config.yaml
```

The Dockerfile uses a multi-stage build and a distroless non-root runtime image.

## Kubernetes

See [examples/k8s.yaml](examples/k8s.yaml) for a deployment where the application keeps its own probes and the sidecar adds external readiness checks on port `9090`.

## Publishing

The Docker workflow builds images on pull requests without pushing. Pushes to `main` publish `:main`. Git tags like `v1.2.3` publish `:1.2.3`, `:1.2`, and `:latest` to `docker.io/keszi000/external-readiness-checker`.

The same workflow tries to keep the Docker Hub description in sync with this README. If Docker Hub rejects the description update, the image publish still succeeds.

Configure these repository secrets:

- `DOCKERHUB_USERNAME`
- `DOCKERHUB_TOKEN`

Create the Docker Hub repository `keszi000/external-readiness-checker` before the first release. The Docker Hub token must be allowed to push images to that repository; updating the repository description may require broader repository metadata permissions.

## Releasing

Releases use semantic version tags in the `vX.Y.Z` format. To publish a release:

```sh
git checkout main
git pull
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

Pushing the tag creates a GitHub Release with generated notes and publishes Docker image tags for the release version, minor version, and `latest`.

## Development

Requires Go 1.25 or newer.

Run tests:

```sh
go test ./...
```

Run vet:

```sh
go vet ./...
```

Run locally:

```sh
GOOGLE_API_KEY=replace-me go run ./cmd/external-readiness-checker --config=examples/config.yaml
```

The test suite covers environment substitution, config validation, secret masking, middleware behavior, HTTP health check threshold behavior, and `/readyz` aggregation.
