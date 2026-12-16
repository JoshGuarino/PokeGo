.PHONY: test test-verbose test-clean test-cover test-cover-verbose tidy lint fmt-check vulncheck validate install

test:
	go run gotest.tools/gotestsum@latest

test-verbose:
	go run gotest.tools/gotestsum@latest --format short-verbose

test-clean:
	go clean -testcache

test-cover:
	go run gotest.tools/gotestsum@latest -- -coverprofile=cover.out ./... 

test-cover-verbose:
	go run gotest.tools/gotestsum@latest --format short-verbose -- -coverprofile=cover.out ./...

tidy:
	go mod tidy

lint:
	go vet ./...

fmt-check:
	@! gofmt -l ./pkg ./internal ./cmd | grep .

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

validate:
	go run ./cmd/validate

install:
	go get .
