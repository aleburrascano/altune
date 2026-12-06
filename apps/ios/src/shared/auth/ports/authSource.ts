export interface AuthUser {
  readonly id: string;
  readonly email?: string | undefined;
}

export interface AuthSession {
  readonly user: AuthUser;
}

export type AuthStateListener = (event: string, session: AuthSession | null) => void;

export interface SessionRead {
  data: { session: AuthSession | null };
}

export interface AuthSubscription {
  data: { subscription: { unsubscribe(): void } };
}

export interface SignOutOptions {
  scope: 'local';
}

export interface SignOutReply {
  error: unknown;
}

export interface AuthSource {
  getSession(): Promise<SessionRead>;
  onAuthStateChange(listener: AuthStateListener): AuthSubscription;
  signOut(options?: SignOutOptions): Promise<SignOutReply>;
  clearPersistedSession(): Promise<void>;
  isRenewing(): boolean;
}
