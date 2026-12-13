import type { components } from '@generated/wire.generated';

type TokenBody = components['schemas']['TokenBody'];
type VerifyRequest = components['schemas']['VerifyRequest'];

export interface AuthUser {
  readonly id: string;
  readonly email?: string | undefined;
}

export interface AuthSession
  extends Pick<TokenBody, 'access_token' | 'expires_in' | 'expires_at' | 'token_type'> {
  readonly user: AuthUser;
}

type AuthApiErrorName = 'AuthApiError' | 'AuthRetryableFetchError' | 'AuthUnknownError';

export class AuthApiError extends Error {
  readonly status: number | undefined;
  readonly code: string | undefined;
  readonly weakReasons: readonly string[];

  constructor(
    name: AuthApiErrorName,
    message: string,
    status: number | undefined,
    code: string | undefined,
    weakReasons: readonly string[] = [],
  ) {
    super(message);
    this.name = name;
    this.status = status;
    this.code = code;
    this.weakReasons = weakReasons;
  }
}

export type AuthChangeEvent = 'INITIAL_SESSION' | 'SIGNED_IN' | 'SIGNED_OUT' | 'TOKEN_REFRESHED';

export type AuthChangeListener = (event: AuthChangeEvent, session: AuthSession | null) => void;

export type SignInFailureReason =
  | 'invalid_credentials'
  | 'email_not_confirmed'
  | 'network'
  | 'too_many_attempts'
  | 'unknown';

export type TransientFailureReason = 'network' | 'too_many_attempts' | 'unknown';

export type SignUpFailureReason =
  | TransientFailureReason
  | 'weak_password'
  | 'already_registered'
  | 'signup_disabled';

export type UpdatePasswordFailureReason = TransientFailureReason | 'weak_password';

export type OAuthProvider = 'google';

export type LinkType = NonNullable<VerifyRequest['type']>;

export interface LinkRequest {
  readonly type: LinkType;
  readonly tokenHash: string;
}

export interface Credentials {
  readonly email: string;
  readonly password: string;
}

export interface CurrentSession {
  readonly session: AuthSession | null;
  readonly error: AuthApiError | null;
}

export type SignInReply =
  | {
      readonly ok: true;
      readonly session: AuthSession;
      readonly weakPassword?: boolean | undefined;
    }
  | { readonly ok: false; readonly reason: SignInFailureReason };

export type SignUpReply =
  | { readonly ok: true; readonly outcome: 'signed-in' | 'awaiting-confirmation' }
  | {
      readonly ok: false;
      readonly reason: SignUpFailureReason;
      readonly weakReasons?: readonly string[] | undefined;
    };

export type TransientReply =
  | { readonly ok: true }
  | { readonly ok: false; readonly reason: TransientFailureReason };

export type PasswordUpdateReply =
  | { readonly ok: true }
  | {
      readonly ok: false;
      readonly reason: UpdatePasswordFailureReason;
      readonly weakReasons?: readonly string[] | undefined;
    };

export type LinkReply =
  | { readonly ok: true; readonly session: AuthSession }
  | { readonly ok: false; readonly reason: TransientFailureReason };

export interface SignOutOptions {
  readonly beforeLocalEnd?: (() => Promise<void>) | undefined;
}

export interface SignOutReply {
  readonly error: AuthApiError | null;
}
