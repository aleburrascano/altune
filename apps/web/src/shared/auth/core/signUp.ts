import { isRecord, textField } from '@shared/auth/core/fields';

export type SignedUpUser = 'awaiting-confirmation' | 'already-registered' | 'unreadable';

export function signedUpUserOf(body: unknown): SignedUpUser {
  if (!isRecord(body) || textField(body, 'id') === undefined) return 'unreadable';
  const identities = body['identities'];
  if (!Array.isArray(identities)) return 'unreadable';
  return identities.length === 0 ? 'already-registered' : 'awaiting-confirmation';
}

const VERIFIER_MARK_SEPARATOR = '/';

export function verifierOf(stored: string): string {
  return stored.split(VERIFIER_MARK_SEPARATOR)[0] ?? stored;
}
