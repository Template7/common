.PHONY: test lint vulncheck check

# tool versions (keep in sync with .github/workflows/test.yaml)
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GOVULNCHECK   = go run golang.org/x/vuln/cmd/govulncheck@v1.9.0

test:
	go test -race -count=1 ./...

lint:
	$(GOLANGCI_LINT) run ./...

vulncheck:
	$(GOVULNCHECK) ./...

# everything CI runs
check: test lint vulncheck
