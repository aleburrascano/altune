import { strings } from '@generated/strings';
import type { LinkType } from '@shared/auth';
import { AUTH_ERROR } from '@shared/failure';

export type LinkKind = 'oauth' | 'confirm' | 'recovery';

type EmailLinkKind = Exclude<LinkKind, 'oauth'>;

export type LinkRefusal = 'no_spendable_credential' | 'otp_type_not_allowed_for_path';

export type LinkIntent =
  | { readonly kind: 'code'; readonly flow: LinkKind; readonly code: string }
  | {
      readonly kind: 'hash';
      readonly flow: EmailLinkKind;
      readonly type: LinkType;
      readonly tokenHash: string;
    }
  | { readonly kind: 'invalid'; readonly cause: LinkRefusal }
  | {
      readonly kind: 'refused';
      readonly errorCode: string | null;
      readonly description: string | null;
    };

export type LinkFailure = 'refused' | 'unreachable';

const MAX_LINK_LENGTH = 4096;
const MAX_DESCRIPTION_LENGTH = 200;
const LEADING_HASH_PATTERN = /^#/;
const OTP_TYPES: Readonly<Record<EmailLinkKind, readonly LinkType[]>> = {
  confirm: ['signup', 'email'],
  recovery: ['recovery'],
};

function paramsOf(search: string, hash: string): URLSearchParams {
  if (search.length + hash.length > MAX_LINK_LENGTH) return new URLSearchParams();
  const params = new URLSearchParams(search);
  new URLSearchParams(hash.replace(LEADING_HASH_PATTERN, '')).forEach((value, name) => {
    params.set(name, value);
  });
  return params;
}

function presentParam(params: URLSearchParams, name: string): string | undefined {
  const value = params.get(name);
  return value === null || value === '' ? undefined : value;
}

function hashIntent(flow: EmailLinkKind, params: URLSearchParams): LinkIntent {
  const tokenHash = presentParam(params, 'token_hash');
  if (tokenHash === undefined) return { kind: 'invalid', cause: 'no_spendable_credential' };
  const type = OTP_TYPES[flow].find((allowed) => allowed === params.get('type'));
  if (type === undefined) return { kind: 'invalid', cause: 'otp_type_not_allowed_for_path' };
  return { kind: 'hash', flow, type, tokenHash };
}

export function linkIntentOf(kind: LinkKind, search: string, hash: string): LinkIntent {
  const params = paramsOf(search, hash);
  const errorCode = presentParam(params, 'error_code') ?? presentParam(params, 'error') ?? null;
  const description = presentParam(params, 'error_description') ?? null;
  if (errorCode !== null || description !== null) {
    return { kind: 'refused', errorCode, description };
  }
  const code = presentParam(params, 'code');
  if (code !== undefined) return { kind: 'code', flow: kind, code };
  if (kind === 'oauth') return { kind: 'invalid', cause: 'no_spendable_credential' };
  return hashIntent(kind, params);
}

export type OAuthFailureCause = 'redirect_lost' | 'code_refused' | 'exchange_failed';

const CANCELLED_CODE = 'access_denied';

export function isCancelledLink(intent: LinkIntent): boolean {
  return intent.kind === 'refused' && intent.errorCode === CANCELLED_CODE;
}

export function oauthFailureCause(intent: LinkIntent, failure: LinkFailure): OAuthFailureCause {
  if (intent.kind === 'invalid') return 'redirect_lost';
  return failure === 'unreachable' ? 'exchange_failed' : 'code_refused';
}

export function credentialKeyOf(intent: LinkIntent): string | null {
  switch (intent.kind) {
    case 'code':
      return `code:${intent.code}`;
    case 'hash':
      return `token_hash:${intent.tokenHash}`;
    case 'invalid':
    case 'refused':
      return null;
  }
}

function serverRefusalText(errorCode: string | null, description: string | null): string {
  if (errorCode === AUTH_ERROR.signupDisabled) return strings.account.auth.signUpClosed.failed;
  if (errorCode === AUTH_ERROR.otpExpired) return strings.account.link.expired.failed;
  if (description === null) return strings.account.link.refused.failed;
  return strings.account.link.declined.failed({
    description: description.slice(0, MAX_DESCRIPTION_LENGTH),
  });
}

export function linkFailureText(intent: LinkIntent, failure: LinkFailure): string {
  if (failure === 'unreachable') return strings.account.link.unreachable.failed;
  if (intent.kind === 'refused') return serverRefusalText(intent.errorCode, intent.description);
  return strings.account.link.refused.failed;
}
