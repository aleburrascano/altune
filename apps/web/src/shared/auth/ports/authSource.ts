import type {
  AuthChangeListener,
  Credentials,
  CurrentSession,
  SignInReply,
  SignOutReply,
} from '@shared/auth/core/authTypes';

export interface AuthSource {
  getSession(): Promise<CurrentSession>;
  signInWithPassword(credentials: Credentials): Promise<SignInReply>;
  signOut(): Promise<SignOutReply>;
  onAuthStateChange(listener: AuthChangeListener): () => void;
}
