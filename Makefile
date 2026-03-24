.PHONY: fmt-check test lint vuln-check dev-check

fmt-check:
	sh ./scripts/fmt-check.sh

test:
	go test ./...

lint:
	golangci-lint run ./...

vuln-check:
	govulncheck ./...

dev-check:
	sh ./scripts/dev-check.sh