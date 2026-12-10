export CGO_ENABLED := 0

BIN  := zmux
DIST := dist
PKG  := ./cmd/zmux

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build linux darwin package screenshots test vet check run install clean help

all: build linux darwin ## Build everything into dist/

help: ## Show targets
	@grep -E '^[a-z]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build for the host into dist/zmux
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN) $(PKG)

linux: ## Build linux amd64 and arm64
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN)-linux-amd64 $(PKG)
	GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN)-linux-arm64 $(PKG)

darwin: ## Build macOS amd64 and arm64
	GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN)-darwin-amd64 $(PKG)
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$(BIN)-darwin-arm64 $(PKG)

package: all ## Pack dist/ binaries into .tar.gz files with checksums
	cd $(DIST) && for f in $(BIN)-*-*; do \
		case $$f in *.tar.gz) continue;; esac; \
		tar -czf $$f.tar.gz --transform "s,^$$f$$,$(BIN)," $$f; \
	done && sha256sum $(BIN)-*.tar.gz > checksums.txt

screenshots: build ## Retake the README screenshots and demo GIF in assets/ (needs vhs, ttyd, ffmpeg, zip, 7z)
	docs/vhs/demo.sh /tmp/zmux-demo
	PATH="$(abspath $(DIST)):$$PATH" vhs docs/vhs/screenshots.tape
	docs/vhs/demo.sh /tmp/zmux-demo
	PATH="$(abspath $(DIST)):$$PATH" vhs docs/vhs/demo.tape

test: ## Run tests
	go test ./...

vet: ## Run go vet
	go vet ./...

check: vet test ## Vet and test

run: build ## Build and run
	$(DIST)/$(BIN)

install: ## Install into $(GOBIN) or $(GOPATH)/bin
	go install $(PKG)

clean: ## Remove dist/
	rm -rf $(DIST)
