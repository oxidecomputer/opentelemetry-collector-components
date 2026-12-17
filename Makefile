.PHONY: build clean test lint fmt build-collector generate-examples

test:
	go test -v ./...

build-collector:
	CGO_ENABLED=0 go tool builder --config collector/manifest.yaml

clean:
	@echo "Cleaning build artifacts..."
	rm -rf dist

generate-examples:
	rm -f example/grafana/dashboards/*.json
	go -C example/grafana run ./generate dashboards

lint:
	go tool golangci-lint run
	go -C example/grafana tool -modfile=../../go.mod golangci-lint run --config ../../.golangci.yml ./...

fmt:
	go tool golangci-lint fmt
