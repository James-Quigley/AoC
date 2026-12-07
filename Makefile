# Run the Go dev container with Apple's `container` CLI
# (https://github.com/apple/container).
#
#   make shell                 # interactive shell with the repo mounted at /workspace
#   make run YEAR=2026 DAY=2   # go run ./2026/2 inside the container
#   make test                  # go test ./... inside the container

IMAGE      ?= aoc-go-dev
GO_VERSION ?= 1
CACHE_VOL  ?= aoc-go-cache
WORKDIR    := /workspace

CONTAINER  ?= container
RUN_FLAGS  := --rm \
	-v "$(CURDIR)":$(WORKDIR) \
	-v $(CACHE_VOL):/root/.cache

.PHONY: help start build volume shell run test clean

help:
	@echo "Targets:"
	@echo "  start   Start the container system service"
	@echo "  build   Build the $(IMAGE) image"
	@echo "  shell   Open an interactive shell in the dev container"
	@echo "  run     go run ./\$$YEAR/\$$DAY (e.g. make run YEAR=2026 DAY=2)"
	@echo "  test    go test ./... in the dev container"
	@echo "  clean   Remove the image and Go cache volume"

start:
	@$(CONTAINER) system status >/dev/null 2>&1 || $(CONTAINER) system start

build: start
	$(CONTAINER) build --build-arg GO_VERSION=$(GO_VERSION) -t $(IMAGE) -f Dockerfile .

volume: start
	@$(CONTAINER) volume inspect $(CACHE_VOL) >/dev/null 2>&1 || $(CONTAINER) volume create $(CACHE_VOL) >/dev/null

shell: build volume
	$(CONTAINER) run -it $(RUN_FLAGS) -w $(WORKDIR) $(IMAGE)

run: build volume
	@test -n "$(YEAR)" -a -n "$(DAY)" || (echo "usage: make run YEAR=<year> DAY=<day>" && exit 1)
	$(CONTAINER) run -it $(RUN_FLAGS) -w $(WORKDIR)/$(YEAR)/$(DAY) $(IMAGE) go run .

test: build volume
	$(CONTAINER) run $(RUN_FLAGS) -w $(WORKDIR) $(IMAGE) go test ./...

clean:
	-$(CONTAINER) image delete $(IMAGE)
	-$(CONTAINER) volume delete $(CACHE_VOL)
