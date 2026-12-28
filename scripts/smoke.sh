#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/tabknit" ./cmd/tabknit

"$TMP_DIR/tabknit" version | grep -q "tabknit v"

"$TMP_DIR/tabknit" demo > "$TMP_DIR/demo.txt"
grep -q "VERIFIED=true" "$TMP_DIR/demo.txt"
grep -q "issues\[25\]" "$TMP_DIR/demo.txt"

cat <<'EOF' > "$TMP_DIR/data.json"
{"service":"payments","items":[{"id":1,"name":"alpha","ok":true},{"id":2,"name":"beta, v2","ok":false}]}
EOF

"$TMP_DIR/tabknit" pack "$TMP_DIR/data.json" --out "$TMP_DIR/data.tab" | grep -q "round-trip verified"
"$TMP_DIR/tabknit" unpack "$TMP_DIR/data.tab" --pretty --out "$TMP_DIR/restored.json" | grep -q "Restored JSON"
grep -q '"beta, v2"' "$TMP_DIR/restored.json"
"$TMP_DIR/tabknit" bench "$TMP_DIR/data.json" --format json | grep -q '"round_trip_verified": true'

echo "smoke test passed"
