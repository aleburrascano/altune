#!/usr/bin/env bash
export name="the server uses every error code, openapi lists exactly the catalog's, and web and iOS never compare a code to a string (error-catalog)"
export tiers="push ci"
export inputs="spec/errors apps/api apps/web/src apps/ios/Altune apps/ios/AltuneKit/Sources scripts/check/error-catalog.mjs scripts/spec/errors.mjs"
export needs="node"
. "$(dirname "$0")/../lib.sh"
node scripts/check/error-catalog.mjs
