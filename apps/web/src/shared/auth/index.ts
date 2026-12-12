export type { AuthClientConfig, AuthClientParts } from '@shared/auth/adapters/http/client';
export { appAuthParts, createAuthClient } from '@shared/auth/adapters/http/client';
export { createAuthStorage } from '@shared/auth/adapters/storage/authStorage';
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
  SignOutOptions,
  SignOutReply,
  SignUpFailureReason,
  SignUpReply,
  TransientFailureReason,
  TransientReply,
  UpdatePasswordFailureReason,
} from '@shared/auth/core/authTypes';
export { AuthApiError } from '@shared/auth/core/authTypes';
export { AUTH_LANDING_PATH } from '@shared/auth/core/landing';
export type { AuthSource } from '@shared/auth/ports/authSource';
export type { AuthStorage } from '@shared/auth/ports/authStorage';
export type { AuthFetch } from '@shared/auth/ports/fetch';
export type { CreatePkcePair, PkcePair } from '@shared/auth/ports/pkce';
export type {
  RefreshSteps,
  RefreshTrigger,
  RefreshWatch,
  RestoreSteps,
  SessionObserver,
} from '@shared/auth/ports/sessionObserver';
export { AuthProvider, useAuthSource } from '@shared/auth/view/AuthProvider';
export type { SessionState } from '@shared/auth/view/useSession';
export { useSession } from '@shared/auth/view/useSession';
