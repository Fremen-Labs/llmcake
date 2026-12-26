.PHONY: build install-hooks tools fmt-check vet test gosec vuln web-lint check-deps no-marshal verify-fast verify verify-image docker-data compose-up

export GOTOOLCHAIN := go1.27.5
export CGO_ENABLED := 0

GOSEC_VERSION := v2.31.0
GOVULN_VERSION := v1.11.0
GOBIN := $(CURDIR)/.tools

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/llmcake ./cmd/llmcake
	sh scripts/hook-mcp.sh

install-hooks: build
	sh scripts/install-hooks.sh $(HOOKS_ARGS)

tools:
	mkdir -p $(GOBIN)
	GOBIN=$(GOBIN) go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	GOBIN=$(GOBIN) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULN_VERSION)

fmt-check:
	@out=$$(gofmt -l $$(find . -name '*.go' -not -path './.tools/*' -not -path '*/node_modules/*')); \
	if [ -n "$$out" ]; then echo "$$out"; echo "gofmt drift"; exit 1; fi

vet:
	go vet ./...

test:
	go test -count=1 -timeout 60s ./...

gosec: tools
	$(GOBIN)/gosec -exclude-dir=node_modules -exclude-dir=.tools ./...

# govulncheck v1.11.0 cannot typecheck the Go 1.27.5 standard library in source mode.
vuln: tools build
	$(GOBIN)/govulncheck -mode=binary bin/llmcake

web-lint:
	@test -d web/node_modules || { echo "web/node_modules is missing. Run npm ci in web/."; exit 1; }
	npm --prefix web run lint
	npm --prefix web audit --audit-level=moderate

check-deps:
	sh scripts/check-deps.sh

no-marshal:
	@if grep -R -n --include='*.go' --exclude='*_test.go' --exclude-dir=.tools --exclude-dir=node_modules json.Marshal .; then \
		echo "json.Marshal is forbidden outside tests"; exit 1; \
	fi

verify-fast: fmt-check vet test gosec vuln web-lint check-deps no-marshal

# Playwright (Chromium only) against llmcake serve. The image scan is verify-image.
verify: verify-fast
	$(MAKE) build
	sh scripts/assemble-web.sh
	cd web && npm exec -- playwright install chromium
	cd web && npm exec -- playwright test --project=chromium

verify-image:
	docker build -t llmcake:local .
	trivy image --scanners vuln,secret,misconfig --exit-code 1 llmcake:local

docker-data:
	mkdir -p docker-data
	chmod 0700 docker-data

compose-up: docker-data
	env UID=$$(id -u) GID=$$(id -g) docker compose up -d
