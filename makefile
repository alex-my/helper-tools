.PHONY: deps test build install i

deps:
	go mod download
	go mod tidy
	go mod verify

test:
	go test ./...

build:
	go build -trimpath -ldflags "-s -w" -o h.exe .

install i:
	@set -e; gobin="$$(go env GOBIN)"; if [ -z "$$gobin" ]; then gobin="$$(go env GOPATH)/bin"; fi; go build -trimpath -ldflags "-s -w" -o "$$gobin/h$$(go env GOEXE)" .; echo "Installed $$gobin/h$$(go env GOEXE)"