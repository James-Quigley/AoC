# Development container for the Go Advent of Code solutions.
# Build and run it with Apple's `container` CLI via the Makefile (`make shell`).

ARG GO_VERSION=1
FROM golang:${GO_VERSION}

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      git \
      jq \
      less \
      make \
      zsh \
 && rm -rf /var/lib/apt/lists/*

# Editor / debugging tooling
RUN go install golang.org/x/tools/gopls@latest \
 && go install github.com/go-delve/delve/cmd/dlv@latest \
 && go install honnef.co/go/tools/cmd/staticcheck@latest \
 && rm -rf /root/.cache/go-build

WORKDIR /workspace

CMD ["zsh"]
