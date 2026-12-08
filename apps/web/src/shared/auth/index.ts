export { appAuthParts, createAuthClient } from '@shared/auth/adapters/http/authClient';
export type { AuthClientConfig, AuthClientParts } from '@shared/auth/adapters/http/authClient';
export { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
export { AuthApiError } from '@shared/auth/core/authTypes';
export type {
  AuthChangeEvent,
  AuthChangeListener,
  AuthSession,
  AuthUser,
  Credentials,
  CurrentSession,
  LinkReply,
  LinkRequest,
  LinkType,
  OAuthProvider,
  PasswordUpdateReply,
  SignInFailureReason,
  SignInReply,
  SignOutReply,
  SignUpFailureReason,
  SignUpReply,
  TransientFailureReason,
  TransientReply,
  UpdatePasswordFailureReason,
} from '@shared/auth/core/authTypes';
export { AUTH_LANDING_PATH } from '@shared/auth/core/landing';
export type { CreatePkcePair, PkcePair } from '@shared/auth/ports/pkce';
export type { AuthFetch } from '@shared/auth/ports/authFetch';
export type { AuthSource } from '@shared/auth/ports/authSource';
export type { AuthStorage } from '@shared/auth/ports/authStorage';
export { AuthProvider, useAuthSource } from '@shared/auth/view/AuthProvider';
export { useSession } from '@shared/auth/view/useSession';
export type { SessionState } from '@shared/auth/view/useSession';
