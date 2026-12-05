#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: LEGACY_AUTH_URL=http://127.0.0.1:19999 AUTH_TEST_DATABASE_URL=postgres://... $0"
  echo "Needs a local copy of the auth schema and the previous auth service running on it. Never point either at staging or prod."
}

for name in LEGACY_AUTH_URL AUTH_TEST_DATABASE_URL; do
  if [ -z "${!name:-}" ]; then
    echo "auth-compat: ${name} is not set"
    usage
    exit 2
  fi
done

case "${LEGACY_AUTH_URL}" in
  http://127.0.0.1:*|http://localhost:*) ;;
  *)
    echo "auth-compat: LEGACY_AUTH_URL must be a local address, got ${LEGACY_AUTH_URL}"
    exit 2
    ;;
esac

here="$(cd "$(dirname "$0")" && pwd)"
email="compat-$(date +%s)-$$@altune.test"
password="Compat-Passw0rd-$$"

signup_status="$(curl -sS -o /dev/null -w '%{http_code}' -X POST "${LEGACY_AUTH_URL}/signup" \
  -H 'Content-Type: application/json' --data "$(printf '{"email":"%s","password":"%s"}' "${email}" "${password}")")"
if [ "${signup_status}" != "200" ]; then
  echo "auth-compat: the previous service refused the sign-up (HTTP ${signup_status}); it must run with sign-up and autoconfirm on in the local copy"
  exit 1
fi

token_body="$(curl -sS --fail-with-body -X POST "${LEGACY_AUTH_URL}/token?grant_type=password" \
  -H 'Content-Type: application/json' --data "$(printf '{"email":"%s","password":"%s"}' "${email}" "${password}")")"
refresh="$(printf '%s' "${token_body}" | sed -n 's/.*"refresh_token":"\([a-z2-7]*\)".*/\1/p')"
if [ -z "${refresh}" ]; then
  echo "auth-compat: the previous service returned no refresh token"
  exit 1
fi

cd "${here}/.."
export INTEGRATION=1
export AUTH_COMPAT_EMAIL="${email}"
export AUTH_COMPAT_PASSWORD="${password}"
export AUTH_COMPAT_REFRESH_TOKEN="${refresh}"
go test -count=1 -run 'TestCompat_' -v ./internal/auth/internal/adapters/handler/
exec go test -count=1 -run 'TestWithAuth_' -v ./internal/app/internal/wiring/
