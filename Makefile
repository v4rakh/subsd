GO ?= GO111MODULE=on CGO_ENABLED=0 go
GO_TEST ?= CGO_ENABLED=1 go
GOOS ?= $(shell $(GO) version | cut -d' ' -f4 | cut -d'/' -f1)
GOARCH ?= $(shell $(GO) version | cut -d' ' -f4 | cut -d'/' -f2)

CMD_GO_FILES ?= ./cmd/subsd

export GO111MODULE=on

PNPM ?= pnpm
GRYPE ?= grype

BIN_DIR = $(shell pwd)/bin
TEST_DIR = $(shell pwd)/coverage
WEB_DIR = $(shell pwd)/frontend
WEB_BUILD_DIR = $(shell pwd)/web/dist
WEB_NODE_DIR = $(shell pwd)/frontend/node_modules
WEB_COVERAGE_DIR = $(shell pwd)/frontend/coverage
WEB_CI_DIR = $(shell pwd)/frontend/ci/*.xml

clean: clean-server clean-web
clean-server:
	@rm -rf ${BIN_DIR}
	@rm -rf ${TEST_DIR}
	@$(GO) clean -testcache
clean-web:
	@rm -rf ${WEB_BUILD_DIR}
	@rm -rf ${WEB_NODE_DIR}
	@rm -rf ${WEB_COVERAGE_DIR}
	@rm -rf ${WEB_CI_DIR}
	@rm -f ${WEB_DIR}/.eslintcache
	@rm -f ${WEB_DIR}/.stylelintcache

dependencies: dependencies-web dependencies-server
dependencies-server:
	$(GO) mod download
dependencies-web:
	cd ${WEB_DIR}; $(PNPM) install --frozen-lockfile

checkstyle: checkstyle-web checkstyle-server
# the web package embeds web/dist, so golangci-lint needs the built web interface
checkstyle-server: build-web
	golangci-lint cache clean
	golangci-lint run
checkstyle-web:
	cd ${WEB_DIR}; $(PNPM) run checkstyle

checkstyle-fix: checkstyle-web-fix checkstyle-server-fix
checkstyle-server-fix: build-web
	golangci-lint cache clean
	golangci-lint run --fix
checkstyle-web-fix:
	cd ${WEB_DIR} && $(PNPM) run format && $(PNPM) run lint:fix && $(PNPM) run i18n-sync && $(PNPM) run lint:style:fix

test:
	$(GO_TEST) test -race -shuffle on -v ./...
	cd ${WEB_DIR}; $(PNPM) run test
# every test, with the coverage of the unit tests
test-coverage:
	@mkdir -p ${TEST_DIR}
	cd ${WEB_DIR}; $(PNPM) run test:coverage
	$(GO_TEST) test -coverprofile ${TEST_DIR}/coverage.out -race -shuffle on -v ./...
	@grep -v -E "_generated.go|\.pb\.go|_test.go|main.go" ${TEST_DIR}/coverage.out > ${TEST_DIR}/coverage.final.out || true
	$(GO_TEST) tool cover -func=${TEST_DIR}/coverage.final.out

scan:
	@NO_COLOR=1 $(GRYPE) -q -o table --file bin/grype.txt --fail-on critical bin/ || true
	@cat ./bin/grype.txt

security: security-server security-web
security-server:
	govulncheck ./... || true
security-web:
	cd ${WEB_DIR}; $(PNPM) audit --audit-level=high || true

build: build-web
	$(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-${GOOS}-${GOARCH} ${CMD_GO_FILES}
build-web: dependencies-web
	cd ${WEB_DIR}; $(PNPM) run build

build-all: build-freebsd-amd64 build-freebsd-arm64 build-darwin-amd64 build-darwin-arm64 build-linux-amd64 build-linux-arm64

build-freebsd-amd64: build-web
	GOOS=freebsd GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-freebsd-amd64 ${CMD_GO_FILES}
build-freebsd-arm64: build-web
	GOOS=freebsd GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-freebsd-arm64 ${CMD_GO_FILES}
build-darwin-amd64: build-web
	GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-darwin-amd64 ${CMD_GO_FILES}
build-darwin-arm64: build-web
	GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-darwin-arm64 ${CMD_GO_FILES}
build-linux-amd64: build-web
	GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-linux-amd64 ${CMD_GO_FILES}
build-linux-arm64: build-web
	GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o ${BIN_DIR}/subsd-linux-arm64 ${CMD_GO_FILES}

dev-server:
	$(GO) run ${CMD_GO_FILES} serve
dev-web: dependencies-web
	cd ${WEB_DIR}; $(PNPM) start

.PHONY: clean clean-server clean-web \
	dependencies dependencies-server dependencies-web \
	checkstyle checkstyle-server checkstyle-web \
	checkstyle-fix checkstyle-web-fix checkstyle-server-fix \
	test test-coverage \
	scan \
	security security-server security-web \
	build build-web build-all \
	build-freebsd-amd64 build-freebsd-arm64 \
	build-darwin-amd64 build-darwin-arm64 \
	build-linux-amd64 build-linux-arm64 \
	dev-server \
	dev-web
