#!/usr/bin/env bash
set -uo pipefail

usage="usage: ios-reads-server.sh <sha>   run inside the altune checkout before a go-api release: fetches the AltStore source (the altstore branch) and the ios-beta-v* tags from IOS_READS_REMOTE (default origin), reads the newest com.altune.app.native version in its apps.json, and checks that every path the generator filter of the tag ios-beta-v<version> lists (apps/ios/AltuneKit/Sources/AltuneAPI/openapi-generator-config.yaml) is in <sha>:apps/api/openapi.json, so a release never strands the newest iOS build; exit 0 every path is served, 1 a path is missing (each one is listed), 2 usage, 3 the source, the tag or a file could not be read"
[ $# -eq 1 ] || { echo "$usage" >&2; exit 2; }
sha=$1
remote=${IOS_READS_REMOTE:-origin}
bundle=com.altune.app.native
config=apps/ios/AltuneKit/Sources/AltuneAPI/openapi-generator-config.yaml
spec=apps/api/openapi.json

stop() {
  echo "ios-reads-server: $1, so the release stops: nothing tells whether the newest iOS build can read this server" >&2
  exit 3
}

source_ref=refs/ios-reads-server/altstore
git fetch --quiet "$remote" "+refs/heads/altstore:$source_ref" '+refs/tags/ios-beta-v*:refs/tags/ios-beta-v*' \
  || stop "the altstore branch and the ios-beta-v tags could not be fetched from $remote"
source_json=$(git show "$source_ref:apps.json") || stop "the altstore branch has no apps.json"
version=$(jq -r --arg bundle "$bundle" '[.apps[] | select(.bundleIdentifier == $bundle) | .versions[0].version] | first // empty' <<<"$source_json") \
  || stop "apps.json on the altstore branch is not JSON"
[ -n "$version" ] || stop "apps.json lists no $bundle version"
tag=ios-beta-v$version
filter=$(git show "refs/tags/$tag:$config") || stop "$tag, the tag of the newest $bundle $version, has no $config"
paths=$(awk '/^filter:/{in_filter=1; next} in_filter && /^  paths:/{in_paths=1; next} in_paths && /^    - [^ #]+ *$/{print $2; next} in_paths && /^(  )?[^ #]/{exit} in_paths{exit 4}' <<<"$filter") \
  || stop "$tag:$config has a line inside its filter paths that is not a path, so the path list cannot be read whole"
[ -n "$paths" ] || stop "$tag:$config lists no filter paths"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git show "$sha:$spec" >"$work/openapi.json" || stop "$sha has no $spec"
missing=$(jq -R -r --slurpfile spec "$work/openapi.json" 'select(length > 0 and $spec[0].paths[.] == null)' <<<"$paths") \
  || stop "$sha:$spec is not JSON"
if [ -n "$missing" ]; then
  while IFS= read -r path; do
    echo "ios-reads-server: $path is called by $bundle $version ($tag), the newest build on AltStore, but $sha does not serve it" >&2
  done <<<"$missing"
  echo "ios-reads-server: publish an iOS build that reads the new routes before this release" >&2
  exit 1
fi
echo "ios-reads-server: every path $bundle $version ($tag) calls is served by $sha"
