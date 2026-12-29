#!/bin/bash
# Builds dist/Venus.exe for Windows: one file with everything in it.
set -e; cd "$(dirname "$0")/.."
mkdir -p dist
L=$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-windows)/lib/x86_64-pc-windows-gnu
[ -f parts/parts.zip ] || go run ./tools/parts "$L/onnxruntime.dll" "$L/sherpa-onnx-c-api.dll"
{ cat LICENSES.txt; printf '\n\n======== GNU General Public License 3 ========\n\n'; cat GPL-3.txt; } > web/licenses.txt
CGO_ENABLED=1 CC=${CC:-x86_64-w64-mingw32-gcc} GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -extldflags '-static-libgcc'" -o dist/Venus.exe .
go run ./tools/gui dist/Venus.exe
