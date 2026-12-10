#!/usr/bin/env bash

set -euo pipefail

: "${EVENT:?EVENT is not set (the workflow github.event_name)}"
TAG_PREFIX=${TAG_PREFIX:-v}

if [ "$EVENT" = "workflow_dispatch" ]; then
  V="${INPUT_VERSION:?INPUT_VERSION is not set for a workflow_dispatch run}"
else
  REF=${GITHUB_REF_NAME:?GITHUB_REF_NAME is not set}
  case "$REF" in
    "$TAG_PREFIX"*) V=${REF#"$TAG_PREFIX"} ;;
    *) echo "::error::tag $REF does not start with $TAG_PREFIX"; exit 1 ;;
  esac
fi

[[ "$V" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] \
  || { echo "::error::version '$V' is not MAJOR.MINOR.PATCH"; exit 1; }

echo "version=$V" >> "${GITHUB_OUTPUT:?GITHUB_OUTPUT is not set}"
echo "Building version $V"
