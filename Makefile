GO ?= go
CGO_ENABLED := 0
LDFLAGS := -s -w
OUT ?= build

.PHONY: all build smoke test showcase crossbuild deps fmt clean

all: build

build:
	mkdir -p $(OUT)
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -ldflags="$(LDFLAGS)" -o $(OUT)/showcase ./cmd/showcase
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -ldflags="$(LDFLAGS)" -o $(OUT)/smoke ./cmd/smoke

smoke:
	CGO_ENABLED=$(CGO_ENABLED) $(GO) run ./cmd/smoke

test:
	CGO_ENABLED=$(CGO_ENABLED) $(GO) test ./... -v

showcase: build
	$(OUT)/showcase

crossbuild:
	mkdir -p $(OUT)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o $(OUT)/smoke-linux-amd64 ./cmd/smoke
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o $(OUT)/smoke-windows-amd64.exe ./cmd/smoke
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o $(OUT)/smoke-darwin-arm64 ./cmd/smoke
	ls -lh $(OUT)/smoke-*

deps:
	@echo "=== executable ldd ==="
	@ldd $(OUT)/smoke 2>/dev/null || echo "run 'make build' first"
	@echo "=== embedded libiup.so ldd (Linux GTK3 driver) ==="
	@mkdir -p $(OUT)
	@gunzip -c "$$(go env GOMODCACHE)/github.com/gen2brain/iup-go/iup@v0.42.0/libs/linux_amd64/libiup.so.gz" > $(OUT)/libiup.so
	@ldd $(OUT)/libiup.so

fmt:
	gofmt -w cmd pkg

clean:
	rm -rf $(OUT)
