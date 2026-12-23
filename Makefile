.PHONY: build tools fmt-check vet test gosec vuln web-lint check-deps no-marshal verify-fast verify verify-image

export GOTOOLCHAIN := go1.27.5
export CGO_ENABLED := 0

GOSEC_VERSION := v2.31.0
GOVULN_VERSION := v1.11.0
GOBIN := $(CURDIR)/.tools

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/llmcake ./cmd/llmcake

tools:
	mkdir -p $(GOBIN)
	GOBIN=$(GOBIN) go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	GOBIN=$(GOBIN) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULN_VERSION)

fmt-check:
	@out=$$(gofmt -l $$(find . -name '*.go' -not -path './.tools/*' -not -path './web/node_modules/*')); \
	if [ -n "$$out" ]; then echo "$$out"; echo "gofmt drift"; exit 1; fi

vet:
	go vet ./...

test:
	go test -count=1 -timeout 60s ./...

gosec: tools
	$(GOBIN)/gosec -exclude-dir=node_modules -exclude-dir=.tools ./...

vuln: tools
	$(GOBIN)/govulncheck ./...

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

# Playwright joins this target when the gallery exists. The image scan is verify-image.
verify: verify-fast
	npm --prefix web run build

verify-image:
	docker build -t llmcake:local .
	trivy image --scanners vuln,secret,misconfig --exit-code 1 llmcake:local
