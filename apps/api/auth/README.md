`auth` signs people in: it serves the `/auth/v1` HTTP surface (password, refresh, PKCE, Google, recovery, verify, logout, user, JWKS) over the `auth` schema and issues the access tokens `platform/auth` verifies.

It runs on its own database pool (the auth role), enabled only when `AUTH_ENABLED` is set. Existing bcrypt hashes and 12-character refresh tokens keep working.

Not implemented: MFA verify, email change, phone, invite, magic link, admin routes, argon2 or scrypt hashes, HMAC refresh tokens.

## Must not

- Read env or import `shared/config`: settings arrive through `Deps`.
- Share a pool with the app role, or query a table without the `auth.` schema prefix.
- Accept a PKCE method other than S256, or redirect outside the allow list.
- Log a password, token, code or key.
- Name an outside vendor in code or docs: name things by role.
