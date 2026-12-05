#!/usr/bin/env bash
export name="supabase auth config self-tests"
export tiers="ci"
export inputs="."
. "$(dirname "$0")/../lib.sh"
bash services/supabase/__tests__/supabase-auth.test.sh
