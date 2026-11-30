.PHONY: build dev test clean release-windows release-windows-slim

WEBKIT_TAGS :=
POWERSHELL ?= pwsh

build:
	wails build $(WEBKIT_TAGS)

dev:
	wails dev $(WEBKIT_TAGS)

test:
	go test ./internal/... ./cli/...

clean:
	rm -rf build/bin

release-windows:
	$(POWERSHELL) -NoProfile -File scripts/release-windows.ps1

release-windows-slim:
	$(POWERSHELL) -NoProfile -File scripts/release-windows.ps1 -Slim
