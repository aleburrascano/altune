import type { LinkType } from '@shared/auth';

export type LinkKind = 'oauth' | 'confirm' | 'recovery';

export type LinkRefusal = 'no_spendable_credential' | 'otp_type_not_allowed_for_path';

export type LinkIntent =
  | { readonly kind: 'oauth'; readonly code: string }
  | {
      readonly kind: 'confirm' | 'recovery';
      readonly type: LinkType;
      readonly tokenHash: string;
    }
  | { readonly kind: 'invalid'; readonly cause: LinkRefusal };

const MAX_LINK_LENGTH = 4096;
const LEADING_HASH_PATTERN = /^#/;
const OTP_TYPES: Readonly<Record<'confirm' | 'recovery', readonly LinkType[]>> = {
  confirm: ['signup', 'email'],
  recovery: ['recovery'],
};

function paramsOf(search: string, hash: string): URLSearchParams {
  if (search.length + hash.length > MAX_LINK_LENGTH) return new URLSearchParams();
  const params = new URLSearchParams(search);
  new URLSearchParams(hash.replace(LEADING_HASH_PATTERN, '')).forEach((value, name) =>
    params.set(name, value),
  );
  return params;
}

function presentParam(params: URLSearchParams, name: string): string | undefined {
  const value = params.get(name);
  return value === null || value === '' ? undefined : value;
}

export function linkIntentOf(kind: LinkKind, search: string, hash: string): LinkIntent {
  const params = paramsOf(search, hash);
  if (kind === 'oauth') {
    const code = presentParam(params, 'code');
    return code === undefined
      ? { kind: 'invalid', cause: 'no_spendable_credential' }
      : { kind: 'oauth', code };
  }
  const tokenHash = presentParam(params, 'token_hash');
  if (tokenHash === undefined) return { kind: 'invalid', cause: 'no_spendable_credential' };
  const type = OTP_TYPES[kind].find((allowed) => allowed === params.get('type'));
  if (type === undefined) return { kind: 'invalid', cause: 'otp_type_not_allowed_for_path' };
  return { kind, type, tokenHash };
}

export function credentialKeyOf(intent: LinkIntent): string | null {
  switch (intent.kind) {
    case 'oauth':
      return `code:${intent.code}`;
    case 'confirm':
    case 'recovery':
      return `token_hash:${intent.tokenHash}`;
    case 'invalid':
      return null;
  }
}
