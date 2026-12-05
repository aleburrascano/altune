#!/usr/bin/env bash
export name="mobile fallow and react-doctor (CI's mobile-quality job runs these)"
export tiers="push"
export inputs="client"
export needs="npm"
export deps="client"
. "$(dirname "$0")/../lib.sh"
cd client
npm run --silent fallow
heavy npm run --silent react-doctor
