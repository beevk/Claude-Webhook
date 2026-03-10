WAILS := $(shell go env GOPATH)/bin/wails

.PHONY: dev build clean install run lint hooks appimage

# Development with hot reload
dev:
	$(WAILS) dev -tags webkit2_41

# Production build
build:
	$(WAILS) build -tags webkit2_41

# Install frontend dependencies
install:
	cd frontend && npm install

# Run the built binary
run:
	./build/bin/claude-hooks-listener

# Clean build artifacts
clean:
	rm -rf build/bin
	rm -rf frontend/dist

# Type-check and lint frontend
lint:
	cd frontend && npx tsc --noEmit

# Install the hook script to Claude Code config
hooks:
	@mkdir -p ~/.claude/hooks
	cp .claude/hooks/notify-app.sh ~/.claude/hooks/notify-app.sh
	chmod +x ~/.claude/hooks/notify-app.sh
	@echo "Hook script installed to ~/.claude/hooks/notify-app.sh"

# Build AppImage for Linux distribution
appimage:
	chmod +x scripts/build-appimage.sh
	./scripts/build-appimage.sh
