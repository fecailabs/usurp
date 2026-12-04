# Contributing

Contributions are welcome. Please open an issue to discuss significant changes before
sending a pull request.

## Development

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing and `go vet ./...` must pass before a pull request.

## Structure

- `internal/cli` parses flags, files, standard input and hosts.
- `internal/resolve` performs CNAME resolution and dangling-delegation detection.
- `internal/service` holds the service fingerprint catalogue.
- `internal/httpx` fetches the host over HTTPS then HTTP.
- `internal/scan` correlates resolution, service and response into a verdict.
- `internal/output` renders human-readable and JSON findings.

Add a service in `internal/service` with its canonical-name targets and the unclaimed-page
fingerprints, drawn from the provider's own error page, and cover it with a test.

## Scope

usurp is for authorised security testing and research. Only test domains you own or are
explicitly permitted to assess.
