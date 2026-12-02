#!/bin/sh
set -eu
# Exact tool versions used for the checked-in generated API. Tools are developer
# dependencies only; the two runtime binaries do not need protoc or Go.
app_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
repo_root=$(CDPATH= cd -- "$app_root/../.." && pwd)
protoc_bin=${PROTOC:-/usr/bin/protoc}
go_plugin=${PROTOC_GEN_GO:-$repo_root/.local-tools/mount-service/bin/protoc-gen-go}
grpc_plugin=${PROTOC_GEN_GO_GRPC:-$repo_root/.local-tools/mount-service/bin/protoc-gen-go-grpc}
test "$("$protoc_bin" --version)" = 'libprotoc 3.21.12'
test "$("$go_plugin" --version)" = 'protoc-gen-go v1.36.10'
test "$("$grpc_plugin" --version)" = 'protoc-gen-go-grpc 1.5.1'
cd "$app_root"
"$protoc_bin" --plugin="protoc-gen-go=$go_plugin" \
  --plugin="protoc-gen-go-grpc=$grpc_plugin" \
  --go_out=. --go_opt=module=mount-service \
  --go-grpc_out=. --go-grpc_opt=module=mount-service api/mount/v1/mount.proto
