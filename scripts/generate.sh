#!/bin/bash
set -eu
cd "$(dirname "$0")/.."

PROTOC=protoc
if ! command -v protoc > /dev/null; then
  PROTOC=protoc.exe
fi

$PROTOC -I ./api/proto \
  --go_out=. --go_opt=module=reviews \
  --go-grpc_out=. --go-grpc_opt=module=reviews \
  --grpc-gateway_out=. --grpc-gateway_opt=module=reviews \
  --openapiv2_out=./internal/api/gateway --openapiv2_opt=json_names_for_fields=false \
  ./api/proto/reviews/v1/reviews.proto

# Both creation methods return HTTP 201 through the gateway.
spec=internal/api/gateway/reviews/v1/reviews.swagger.json
sed -i 's/"200": {/"201": {/g' "$spec"
