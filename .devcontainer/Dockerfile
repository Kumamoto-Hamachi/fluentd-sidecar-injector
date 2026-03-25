FROM mcr.microsoft.com/devcontainers/go:1.26

ARG CONTROLLER_TOOLS_TAG=v0.18.0
ARG KIND_VERSION=v0.29.0

# controller-gen (CRD/RBAC manifest generation)
RUN curl -sSL -o /usr/local/bin/controller-gen \
        "https://github.com/kubernetes-sigs/controller-tools/releases/download/${CONTROLLER_TOOLS_TAG}/controller-gen-linux-amd64" \
    && chmod +x /usr/local/bin/controller-gen

# kind (E2E tests)
RUN curl -sSL -o /usr/local/bin/kind \
        "https://github.com/kubernetes-sigs/kind/releases/download/${KIND_VERSION}/kind-linux-amd64" \
    && chmod +x /usr/local/bin/kind

# Node.js (required by claude-code feature)
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

# golangci-lint
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b /usr/local/bin

# ginkgo (E2E test runner)
RUN go install github.com/onsi/ginkgo/v2/ginkgo@latest \
    && mv /go/bin/ginkgo /usr/local/bin/ginkgo

# Pre-download Go module dependencies (source isn't available at build time,
# so copy only go.mod/go.sum and use `go mod download` instead of `go mod tidy`)
COPY go.mod go.sum /tmp/gomod/
RUN cd /tmp/gomod && go mod download && rm -rf /tmp/gomod

# Fix Go module cache ownership so vscode user can run go mod tidy/download
RUN chown -R vscode:golang /go/pkg
