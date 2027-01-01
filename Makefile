.PHONY: build all install clean run fmt-check test race coverage race-coverage vet staticcheck vuln secrets check bench terminal-test openssh-test
.PHONY: e2e e2e-smoke e2e-fault e2e-soak e2e-container e2e-check acceptance verify-binary endurance perf

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.Version=$(VERSION)"
COVERAGE_PROFILE ?= coverage.out
DURATION ?= 30m

build:
	go build -trimpath $(LDFLAGS) -o bin/intun ./cmd/intun

all:
	GOOS=darwin GOARCH=amd64 go build -trimpath $(LDFLAGS) -o bin/intun-darwin-amd64 ./cmd/intun
	GOOS=darwin GOARCH=arm64 go build -trimpath $(LDFLAGS) -o bin/intun-darwin-arm64 ./cmd/intun
	GOOS=linux GOARCH=amd64 go build -trimpath $(LDFLAGS) -o bin/intun-linux-amd64 ./cmd/intun
	GOOS=linux GOARCH=arm64 go build -trimpath $(LDFLAGS) -o bin/intun-linux-arm64 ./cmd/intun
	GOOS=windows GOARCH=amd64 go build -trimpath $(LDFLAGS) -o bin/intun-windows-amd64.exe ./cmd/intun

install: build
	cp bin/intun /usr/local/bin/

run:
	go run ./cmd/intun

clean:
	rm -rf bin/

test:
	go test -v ./...

race:
	go test -race ./...

race-coverage: TEST_FLAGS += -race
coverage race-coverage:
	go test $(TEST_FLAGS) -coverpkg=./... -coverprofile="$(COVERAGE_PROFILE)" ./...
	./scripts/check-coverage.sh "$(COVERAGE_PROFILE)"

bench:
	go test -run '^$$' -bench . -benchmem ./...

terminal-test: build
	expect scripts/terminal-smoke.exp ./bin/intun

openssh-test:
	go test -tags=openssh -run '^TestOpenSSH$$' -count=1 -timeout=45s ./internal/platform

e2e-check:
	go vet -C tests/e2e -mod=readonly ./...
	go test -C tests/e2e -mod=readonly ./internal/...
	go run -C tests/e2e honnef.co/go/tools/cmd/staticcheck@v0.7.0 ./...
	go run -C tests/e2e golang.org/x/vuln/cmd/govulncheck@v1.6.0 -test ./...

e2e-smoke:
	bash scripts/e2e.sh smoke $(E2E_FLAGS) -run '^(TestTerminal|TestTCP|TestSOCKS|TestUDP|TestSFTPFile)$$'

e2e:
	bash scripts/e2e.sh regression $(E2E_FLAGS) -skip '^TestSoak$$'

e2e-fault:
	bash scripts/e2e.sh fault $(E2E_FLAGS) -run '^(TestFault|TestHostTrust|TestUDPStartupFailure|TestSFTPCancel)$$'

e2e-soak:
	bash scripts/e2e.sh soak $(E2E_FLAGS) -run '^TestSoak$$'

endurance:
	INTUN_E2E_DURATION="$(DURATION)" bash scripts/e2e.sh endurance $(E2E_FLAGS) -run '^TestEndurance$$'

perf:
	INTUN_E2E_PERF=1 bash scripts/e2e.sh perf $(E2E_FLAGS) -run '^(TestPerformance|TestSFTPVolume)$$'

e2e-container:
	docker compose -f tests/e2e/docker/compose.yaml run --build --rm acceptance

acceptance: check e2e-check build
	$(MAKE) verify-binary INTUN_E2E_BIN="$(CURDIR)/bin/intun"

# Never build a substitute for a release candidate.
verify-binary: openssh-test
	test -x "$(INTUN_E2E_BIN)"
	expect scripts/terminal-smoke.exp "$(INTUN_E2E_BIN)"
	INTUN_E2E_REQUIRE_IPV6=1 INTUN_E2E_BIN="$(INTUN_E2E_BIN)" bash scripts/e2e.sh acceptance $(E2E_FLAGS)

vet:
	go vet ./...

fmt-check:
	test -z "$$(gofmt -l .)"

staticcheck:
	go run honnef.co/go/tools/cmd/staticcheck@v0.7.0 ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...

secrets:
	go run github.com/zricethezav/gitleaks/v8@v8.28.0 detect --no-banner --redact --source .
	go run github.com/zricethezav/gitleaks/v8@v8.28.0 dir --no-banner --redact .

check: fmt-check vet staticcheck race-coverage vuln secrets
