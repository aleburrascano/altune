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
  SignInFailureReason,
  SignInReply,
  SignOutReply,
} from '@shared/auth/core/authTypes';
export type { AuthFetch } from '@shared/auth/ports/authFetch';
export type { AuthSource } from '@shared/auth/ports/authSource';
export type { AuthStorage } from '@shared/auth/ports/authStorage';
export { AuthProvider, useAuthSource } from '@shared/auth/view/AuthProvider';
export { useSession } from '@shared/auth/view/useSession';
export type { SessionState } from '@shared/auth/view/useSession';
