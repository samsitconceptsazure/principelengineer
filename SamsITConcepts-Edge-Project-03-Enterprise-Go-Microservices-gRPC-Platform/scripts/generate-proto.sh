#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../backend"
command -v protoc >/dev/null || { echo 'Install protobuf compiler: brew install protobuf';exit 1; }
export PATH="$(go env GOPATH)/bin:$PATH"
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
module=github.com/samsitconcepts/edge-grpc
for contract in retail/v1/retail.proto compat/product_v0.proto;do
  protoc -I proto --go_out=. --go_opt=module="$module" --go-grpc_out=. --go-grpc_opt=module="$module" "proto/$contract"
done
