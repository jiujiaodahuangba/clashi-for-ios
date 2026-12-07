#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ "$(uname -s)" != Darwin ]]; then
  echo 'Building the iOS project requires macOS and Xcode.' >&2
  exit 1
fi
for program in go xcodegen xcodebuild xcrun; do
  command -v "$program" >/dev/null || { echo "Missing: $program" >&2; exit 1; }
done
xcrun --sdk iphoneos --show-sdk-path >/dev/null

if [[ ! -f Local.xcconfig ]]; then
  cp Local.example.xcconfig Local.xcconfig
fi
tools="$PWD/.tools"
frameworks="$PWD/Frameworks"
mkdir -p "$tools" "$frameworks"
export GOBIN="$tools"
export PATH="$tools:$PATH"
mobile_version=v0.1.12
tags=with_gvisor,with_quic,with_wireguard,with_utls,with_low_memory

go mod tidy
go install "github.com/sagernet/gomobile/cmd/gomobile@$mobile_version" \
  "github.com/sagernet/gomobile/cmd/gobind@$mobile_version"
go test -tags "$tags" ./core
gomobile bind -target ios -iosversion 17.0 -trimpath -tags "$tags" \
  -o "$frameworks/ClashiCore.xcframework" ./core
xcodegen generate --spec project.yml
