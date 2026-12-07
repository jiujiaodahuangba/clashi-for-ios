#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

bash scripts/prepare-ios.sh
mkdir -p .build
xcodebuild archive -project Clashi.xcodeproj -scheme Clashi -configuration Release \
  -destination 'generic/platform=iOS' -archivePath "$PWD/.build/Clashi.xcarchive" \
  -allowProvisioningUpdates

if [[ $# -gt 0 ]]; then
  xcodebuild -exportArchive -archivePath "$PWD/.build/Clashi.xcarchive" \
    -exportPath "$PWD/.build/ipa" -exportOptionsPlist "$1" -allowProvisioningUpdates
else
  echo 'Archive created. Use Xcode Organizer to choose a private distribution method.'
fi
