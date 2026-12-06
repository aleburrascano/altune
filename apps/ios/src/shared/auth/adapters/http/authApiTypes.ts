export interface AuthApiUser {
  readonly id: string;
  readonly email?: string | undefined;
  readonly identities?: readonly unknown[] | null | undefined;
}

export interface AuthApiSession {
  readonly access_token: string;
  readonly refresh_token?: string | undefined;
  readonly expires_in: number;
  readonly expires_at?: number | undefined;
  readonly token_type: string;
  readonly user: AuthApiUser;
}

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

export interface VerifyRequest {
  type: OtpType;
  token_hash: string;
}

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
