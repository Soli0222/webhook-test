# webhook-test

Go HTTP server for testing webhook delivery. `main.go` handles requests; `Dockerfile` and `helm/webhook-test/` describe deployment. The server logs request headers and bodies, so use only synthetic data for QA.

## Validation

From the repository root with the Go version in `go.mod` and golangci-lint v2.16.0:

```sh
go mod tidy -diff
golangci-lint run
go test -race ./...
docker build --tag webhook-test:ci .
```

The handler tests run in memory without a listener or external credentials. See the [README](README.md#ローカル-qa) for the optional pre-commit hook.
