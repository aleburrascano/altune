#!/usr/bin/env bash
export name="every row of the client's offline list has a network-off test (client-offline-list)"
export tiers="push ci"
export inputs="apps/expo/src scripts/check/client-offline-list.sh"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/client-offline-list.sh
