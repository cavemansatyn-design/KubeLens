.PHONY: build test test-integration lint fmt run-example run-ui docker-build clean

BINARY := bin/kubelens
GO := go

build:
	$(GO) build -o $(BINARY) ./cmd/kubelens

test:
	$(GO) test ./...

test-integration:
	bash test/integration/run.sh

lint:
	$(GO) vet ./...

fmt:
	@gofmt -w .
	@test -z "$$($(GO) fmt ./...)"

run-example: build
	./$(BINARY) analyze examples/insecure-pod.yaml --policy examples/policies/basic.yaml

run-ui: build
	./$(BINARY) serve --addr 127.0.0.1:8080

docker-build:
	docker build -t kubelens .

clean:
	rm -rf bin/
