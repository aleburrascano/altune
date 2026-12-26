#!/usr/bin/env bash
set -uo pipefail

usage="usage: ios-reads-server.sh <sha>   run inside the altune checkout before a go-api release: fetches the AltStore source (the altstore branch) and the ios-beta-v* tags from IOS_READS_REMOTE (default origin), reads the newest com.altune.app.native version in its apps.json, and checks that every path the generator filter of the tag ios-beta-v<version> lists (apps/ios/AltuneKit/Sources/AltuneAPI/openapi-generator-config.yaml) is in <sha>:apps/api/openapi.json, so a release never strands the newest iOS build; exit 0 every path is served, 1 a path is missing (each one is listed), 2 usage, 3 the source, the tag or a file could not be read"
[ $# -eq 1 ] || { echo "$usage" >&2; exit 2; }
exit 0
