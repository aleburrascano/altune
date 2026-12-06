#!/usr/bin/env bash
export name="mobile fallow and react-doctor (CI's mobile-quality job runs these)"
export tiers="push"
export inputs="apps/ios"
export needs="npm"
export deps="apps/ios"
. "$(dirname "$0")/../lib.sh"
cd apps/ios
npm run --silent fallow
heavy npm run --silent react-doctor
