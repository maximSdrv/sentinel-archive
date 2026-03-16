#!/usr/bin/env bash
set -e

GOBIN="$(go env GOPATH)/bin"
export PATH="$GOBIN:$PATH"

install_if_missing() {
  local pkg="$1"
  local bin="$2"
  if ! which "$bin" > /dev/null 2>&1; then
    echo "Installing $pkg ..."
    go install "$pkg"
  fi
}

install_if_missing "google.golang.org/protobuf/cmd/protoc-gen-go@latest"         protoc-gen-go
install_if_missing "connectrpc.com/connect/cmd/protoc-gen-connect-go@latest"     protoc-gen-connect-go

buf generate api/proto --clean
echo "Generated internal/generated/api/proto successfully"
