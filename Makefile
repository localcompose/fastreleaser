# Makefile for local build, test, and manual release of fastreleaser

# Project settings
REPO := localcompose/fastreleaser
BINARY_NAME := fastreleaser
VERSION := v1.0.0
DIST_DIR := dist
OS := linux
ARCH := amd64

# Derived vars
BUILD_OUTPUT := $(DIST_DIR)

auth.login:
	unset GITHUB_TOKEN
	@echo "Token is $$GITHUB_TOKEN"
	gh auth login --web --git-protocol https --scopes "gist,read:org,repo,workflow"

# --- Utility checks ---
check:
	@gh auth status || (echo "❌ Please login with 'gh auth login'" && exit 1)

# --- Clean ---
clean:
	rm -rf $(DIST_DIR)
	@echo "🧹 Cleaned build artifacts."

# --- Build for Linux/AMD64 ---
build: clean
	mkdir -p $(DIST_DIR)
	go fmt ./...
	GOOS=$(OS) GOARCH=$(ARCH) go build -o $(BUILD_OUTPUT)/ ./...
	@echo "✅ Built binary at $(BUILD_OUTPUT)/$(BINARY_NAME)"

# --- Run tests locally ---
test:
	go clean -testcache
	go test ./... -v

# --- Run the built binary ---
run:
	@if [ ! -f $(BUILD_OUTPUT)/$(BINARY_NAME) ]; then \
		echo "❌ Please run 'make build' or 'make download' first."; \
		exit 1; \
	fi
	@echo "🚀 Running $(BINARY_NAME) from $(BUILD_OUTPUT)/"
	@chmod +x $(BUILD_OUTPUT)/$(BINARY_NAME)
	$(BUILD_OUTPUT)/$(BINARY_NAME)
	$(BUILD_OUTPUT)/$(BINARY_NAME) create --help

# --- Manual release (overwrites v1.0.0 and marks latest) ---
release: check build
	@echo "🧹 Cleaning up existing hg release and git tag (if any)..."
	gh release delete $(VERSION) --yes --repo $(REPO) || true
	@if git rev-parse $(VERSION) >/dev/null 2>&1; then \
		git tag -d $(VERSION) || true; \
	fi

	@echo "🚀 Creating or updating release $(VERSION)..."
	gh release create $(VERSION) $(BUILD_OUTPUT)/$(BINARY_NAME) \
		--title "$(VERSION)" \
		--notes "Manual test release build for $(OS)/$(ARCH)" \
		--latest \
		--prerelease=false \
		--target main \
		--repo $(REPO)

	@echo "✅ Release $(VERSION) uploaded and marked as latest."

# --- Download release asset (latest or specific version) ---
# Example:
#   make download            -> downloads latest
#   make download VERSION=v1.0.0 -> downloads specific version
download: clean
	@echo "⬇️  Downloading release $(VERSION) from $(REPO)..."
	@mkdir -p $(DIST_DIR)
	@gh release download $(VERSION) \
		--pattern "$(BINARY_NAME)" \
		--repo $(REPO) \
		--dir $(DIST_DIR)
	@chmod +x $(DIST_DIR)/$(BINARY_NAME)
	@echo "✅ Downloaded and made executable: $(DIST_DIR)/$(BINARY_NAME)"

.PHONY: all build test clean release download run check
