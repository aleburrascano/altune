import type {
  AuthChangeListener,
  Credentials,
  CurrentSession,
  LinkReply,
  LinkRequest,
  OAuthProvider,
  PasswordUpdateReply,
  SignInReply,
  SignOutOptions,
  SignOutReply,
  SignUpReply,
  TransientReply,
} from '@shared/auth/core/authTypes';

export interface AuthSource {
  getSession(): Promise<CurrentSession>;
  signInWithPassword(credentials: Credentials): Promise<SignInReply>;
  signUp(credentials: Credentials): Promise<SignUpReply>;
  requestPasswordReset(email: string): Promise<TransientReply>;
  updatePassword(password: string): Promise<PasswordUpdateReply>;
  signOutOtherSessions(): Promise<SignOutReply>;
  startOAuth(provider: OAuthProvider): Promise<TransientReply>;
  exchangeCode(code: string): Promise<LinkReply>;
  verifyLink(request: LinkRequest): Promise<LinkReply>;
  signOut(options?: SignOutOptions): Promise<SignOutReply>;
  onAuthStateChange(listener: AuthChangeListener): () => void;
}
