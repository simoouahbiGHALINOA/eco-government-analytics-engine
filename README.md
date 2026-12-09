# eco-government-analytics-engine

Offline Go analytics for public-service caseload, SLA performance, completions, and monthly intake/completion trends. `Analyze` validates case records and computes reproducible metrics without exporting or persisting constituent data.

## Run

```powershell
go run ./cmd/demo
```

The demo emits a JSON report. SLA compliance uses completed cases and unresolved cases past due; cases not yet due are excluded from the SLA denominator. Completion rate is completed cases divided by all cases.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project docs

- [Architecture](docs/architecture.md)
- [Project site](https://simoouahbighalinoa.github.io/eco-government-analytics-engine/)

The GitHub Pages workflow publishes `docs/` from `main`.