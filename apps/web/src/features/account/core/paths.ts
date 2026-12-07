export const ACCOUNT_PATH = {
  signIn: '/sign-in',
  signUp: '/sign-up',
  forgotPassword: '/forgot-password',
  resetPassword: '/reset-password',
} as const;

export interface RecoveryEntry {
  readonly recovery: true;
}

export const RECOVERY_ENTRY: RecoveryEntry = { recovery: true };

export function isRecoveryEntry(state: unknown): boolean {
  return (
    typeof state === 'object' && state !== null && 'recovery' in state && state.recovery === true
  );
}
