#!/usr/bin/env bash

set -euo pipefail

VERSION=${VERSION:?VERSION is not set}
BUILD_NUMBER=${BUILD_NUMBER:?BUILD_NUMBER is not set}
RUNNER_TEMP=${RUNNER_TEMP:?RUNNER_TEMP is not set}
PROJECT=${PROJECT:-apps/ios/Altune.xcodeproj}
SCHEME=${SCHEME:-Altune}

[ -d "$PROJECT" ] || { echo "::error::no Xcode project at $PROJECT (run from the repo root)"; exit 1; }
[[ "$BUILD_NUMBER" =~ ^[0-9]+$ ]] || { echo "::error::BUILD_NUMBER '$BUILD_NUMBER' is not a number"; exit 1; }

echo "Project=$PROJECT Scheme=$SCHEME MARKETING_VERSION=$VERSION CURRENT_PROJECT_VERSION=$BUILD_NUMBER"
xcodebuild archive \
  -project "$PROJECT" \
  -scheme "$SCHEME" \
  -configuration Release \
  -sdk iphoneos \
  -destination 'generic/platform=iOS' \
  -archivePath "$RUNNER_TEMP/Altune.xcarchive" \
  -skipPackagePluginValidation \
  MARKETING_VERSION="$VERSION" \
  CURRENT_PROJECT_VERSION="$BUILD_NUMBER" \
  CODE_SIGNING_ALLOWED=NO \
  CODE_SIGNING_REQUIRED=NO \
  CODE_SIGN_IDENTITY="" \
  DEVELOPMENT_TEAM=""
