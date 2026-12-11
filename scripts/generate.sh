#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
protoc -I api --go_out=paths=source_relative:api --go-grpc_out=paths=source_relative:api --grpc-gateway_out=paths=source_relative:api --openapiv2_out=api api/game.proto
python3 scripts/swagger.py
