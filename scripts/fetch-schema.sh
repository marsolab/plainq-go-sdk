#!/usr/bin/env bash
set -euo pipefail

VTPROTO_URL="${1:?vtprotobuf archive URL required}"
PROTOBUF_URL="${2:?protocolbuffers archive URL required}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "Downloading vtprotobuf archive..."
curl -fsSL -o "$TMP/vtproto.zip" "$VTPROTO_URL"
echo "Downloading protocolbuffers archive..."
curl -fsSL -o "$TMP/protobuf.zip" "$PROTOBUF_URL"

unzip -qo "$TMP/vtproto.zip" -d "$TMP/vtproto"
unzip -qo "$TMP/protobuf.zip" -d "$TMP/protobuf"

mkdir -p "$ROOT/v1"

VTPROTO_FILE="$(find "$TMP/vtproto" -name 'schema_vtproto.pb.go' | head -n1)"
PROTO_FILE="$(find "$TMP/protobuf" -path '*/schema.pb.go' ! -name '*protoopaque*' | head -n1)"

if [[ -z "${VTPROTO_FILE}" || -z "${PROTO_FILE}" ]]; then
  echo "failed to locate generated files in archives" >&2
  exit 1
fi

cp "$PROTO_FILE" "$ROOT/v1/schema.pb.go"
cp "$VTPROTO_FILE" "$ROOT/v1/schema_vtproto.pb.go"

echo "Updated:"
echo "  v1/schema.pb.go"
echo "  v1/schema_vtproto.pb.go"
