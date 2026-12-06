import type { components } from '@generated/wire.generated';

type TokenBody = components['schemas']['TokenBody'];

export interface AuthUser {
  readonly id: string;
  readonly email?: string | undefined;
}

export interface AuthSession extends Pick<
  TokenBody,
  'access_token' | 'expires_in' | 'expires_at' | 'token_type'
> {
  readonly user: AuthUser;
}

type AuthApiErrorName = 'AuthApiError' | 'AuthRetryableFetchError' | 'AuthUnknownError';

export class AuthApiError extends Error {
  readonly status: number | undefined;
  readonly code: string | undefined;

  constructor(
    name: AuthApiErrorName,
    message: string,
    status: number | undefined,
    code: string | undefined,
  ) {
    super(message);
    this.name = name;
    this.status = status;
    this.code = code;
  }
}

export type AuthChangeEvent = 'INITIAL_SESSION' | 'SIGNED_IN' | 'SIGNED_OUT' | 'TOKEN_REFRESHED';

export type AuthChangeListener = (event: AuthChangeEvent, session: AuthSession | null) => void;

export type SignInFailureReason =
  'invalid_credentials' | 'email_not_confirmed' | 'network' | 'too_many_attempts' | 'unknown';

export interface Credentials {
  readonly email: string;
  readonly password: string;
}

export interface CurrentSession {
  readonly session: AuthSession | null;
  readonly error: AuthApiError | null;
}

export type SignInReply =
  | { readonly ok: true; readonly session: AuthSession }
  | { readonly ok: false; readonly reason: SignInFailureReason };

export interface SignOutReply {
  readonly error: AuthApiError | null;
}
