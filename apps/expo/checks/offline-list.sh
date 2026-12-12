#!/usr/bin/env bash
export name="every row of the client's offline list has a network-off test (apps/expo/scripts/offline-list.sh)"
export tiers="push ci"
export inputs="apps/expo/src apps/expo/scripts/offline-list.sh"
. "${CHECK_ROOT:?}/scripts/check/lib.sh"
bash apps/expo/scripts/offline-list.sh
