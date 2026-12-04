.PHONY: all fmt vet hex golangci lint test demo
all: lint test demo

fmt:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

hex:
	scripts/check-hexagonal.sh

golangci:
	@if command -v golangci-lint >/dev/null; then golangci-lint run ./...; else echo "golangci-lint no instalado: se omite"; fi

lint: fmt vet hex golangci

# -short saltea la aceptación y las corridas de go test sobre el ejemplo; corren en make demo.
test:
	go test -race -short -count=1 ./...

demo:
	go build -o bin/blast ./cmd/blast
	scripts/demo.sh bin/blast
