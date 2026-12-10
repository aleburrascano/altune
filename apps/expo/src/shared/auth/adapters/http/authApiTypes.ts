import type { Optional, Override, WireSchemas } from '@shared/wire';

type UserBody = WireSchemas['UserBody'];
type TokenBody = WireSchemas['TokenBody'];

export type AuthApiUser = Optional<
  Override<Pick<UserBody, 'id' | 'email' | 'identities'>, 'identities', readonly unknown[] | null>,
  'email' | 'identities'
>;

export type AuthApiSession = Optional<
  Override<
    Override<
      Pick<
        TokenBody,
        'access_token' | 'refresh_token' | 'expires_in' | 'expires_at' | 'token_type' | 'user'
      >,
      'token_type',
      string
    >,
    'user',
    AuthApiUser
  >,
  'refresh_token' | 'expires_at'
>;

type AuthApiErrorName =
  | 'AuthApiError'
  | 'AuthRetryableFetchError'
  | 'AuthWeakPasswordError'
  | 'AuthSessionMissingError'
  | 'AuthUnknownError';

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

export type AuthChangeEvent =
  | 'INITIAL_SESSION'
  | 'SIGNED_IN'
  | 'SIGNED_OUT'
  | 'TOKEN_REFRESHED'
  | 'PASSWORD_RECOVERY'
  | 'USER_UPDATED';

export type AuthChangeListener = (event: AuthChangeEvent, session: AuthApiSession | null) => void;

export type SignOutScope = 'global' | 'local' | 'others';

export type OtpType = 'signup' | 'invite' | 'magiclink' | 'recovery' | 'email_change' | 'email';

interface SessionAndUser {
  session: AuthApiSession | null;
  user: AuthApiUser | null;
}

export type SessionReply =
  | { data: { session: AuthApiSession; user: AuthApiUser | null }; error: null }
  | { data: { session: null; user: null }; error: AuthApiError };

export interface SignUpReply {
  data: SessionAndUser;
  error: AuthApiError | null;
}

export interface CurrentSession {
  data: { session: AuthApiSession | null };
  error: AuthApiError | null;
}

export interface FailureOnly {
  error: AuthApiError | null;
}

export interface AuthorizationReply {
  data: { provider: string; url: string | null };
  error: AuthApiError | null;
}

export interface Unsubscribable {
  unsubscribe(): void;
}

export interface Subscription {
  data: { subscription: Unsubscribable };
}

export interface Credentials {
  email: string;
  password: string;
}

export interface SignUpRedirect {
  emailRedirectTo?: string | undefined;
}

export interface SignUpRequest extends Credentials {
  options?: SignUpRedirect;
}

export interface RecoveryRedirect {
  redirectTo?: string;
}

export interface NewPassword {
  password: string;
}

export interface LogoutRequest {
  scope?: SignOutScope;
}

export interface ProviderOptions {
  redirectTo?: string;
  skipBrowserRedirect?: boolean;
}

export interface ProviderRequest {
  provider: string;
  options?: ProviderOptions;
}

export type VerifyRequest = Override<
  Required<Pick<WireSchemas['VerifyRequest'], 'type' | 'token_hash'>>,
  'type',
  OtpType
>;

export interface AuthApi {
  signInWithPassword(credentials: Credentials): Promise<SessionReply>;
  signUp(request: SignUpRequest): Promise<SignUpReply>;
  resetPasswordForEmail(email: string, options?: RecoveryRedirect): Promise<FailureOnly>;
  updateUser(attributes: NewPassword): Promise<FailureOnly>;
  signOut(options?: LogoutRequest): Promise<FailureOnly>;
  signInWithOAuth(request: ProviderRequest): Promise<AuthorizationReply>;
  exchangeCodeForSession(code: string): Promise<SessionReply>;
  verifyOtp(request: VerifyRequest): Promise<SessionReply>;
  getSession(): Promise<CurrentSession>;
  onAuthStateChange(listener: AuthChangeListener): Subscription;
}
