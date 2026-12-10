# opencode-ci developer recipes
set shell := ["bash", "-euo", "pipefail", "-c"]

default:
    @just --list

fmt:
    gofmt -w ./cmd ./internal

vet:
    go vet ./...

test:
    go test ./... -race -count=1

build:
    go build -trimpath -o ./bin/opencode-ci ./cmd/opencode-ci

lint:
    gofmt -l ./cmd ./internal
    go vet ./...
    
ci: fmt vet test build
    @git diff --exit-code -- ./cmd ./internal

nix-build:
    nix build .#opencode-ci --print-out-paths

nix-check:
    nix flake check --no-build
