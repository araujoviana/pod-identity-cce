.PHONY: build test clean deploy run-e2e docker-build cleanup

build:
	go build -o bin/pod-identity-tester ./cmd/pod-identity-tester

test:
	go test ./... -v -short

test-e2e:
	go test ./test/e2e/... -v -timeout 30m

clean:
	rm -rf bin/

deploy:
	./scripts/deploy.sh

run-e2e:
	./scripts/run-tests.sh

docker-build:
	docker build -t pod-identity-tester:latest .

cleanup:
	./scripts/cleanup.sh
