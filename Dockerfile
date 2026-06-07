# ===============================================================
# GO_VERSION: automatically update to most recent via dependabot
FROM golang:1.26.4 AS builder
WORKDIR /workspace

COPY go.mod go.mod
COPY go.sum go.sum

RUN go mod download all

COPY ./ ./

ARG VERSION
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} \
    go build -o go-coverage ./cmd/go-coverage

RUN chmod +x docker-entrypoint.sh

# ===============================================================
FROM debian:bookworm-slim
WORKDIR /

COPY --from=builder /workspace/docker-entrypoint.sh /docker-entrypoint.sh
COPY --from=builder /workspace/go-coverage .
COPY --from=builder /usr/local/go/bin/go /usr/local/go/bin/go
ENV PATH="${PATH}:/usr/local/go/bin"
ENTRYPOINT ["/docker-entrypoint.sh"]