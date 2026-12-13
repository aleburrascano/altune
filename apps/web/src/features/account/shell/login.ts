import type { Attempt } from '@features/account/core/attempt';
import { causeOfReason } from '@features/account/core/failureCause';
import { signInFailureText } from '@features/account/core/signIn';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure, sinceMs, startedAt } from '@features/account/shell/deps';
import type { Credentials } from '@shared/auth';
import type { Journey } from '@shared/telemetry';
import { endSessionEstablished } from '@shared/telemetry';

export async function attemptSignIn(
  deps: AccountDeps,
  journey: Journey<'signin_submitted'>,
  credentials: Credentials,
): Promise<Attempt<boolean>> {
  const { source, telemetry } = deps;
  const requestStartedAt = startedAt(telemetry);
  const reply = await source.signInWithPassword(credentials);
  const tokenRequestMs = sinceMs(telemetry, requestStartedAt);
  if (reply.ok) {
    emit(telemetry, endSessionEstablished(journey, { token_request_ms: tokenRequestMs }));
    return { ok: true, done: reply.weakPassword === true };
  }
  const text = signInFailureText(reply.reason);
  recordFailure(telemetry, 'signin', causeOfReason(reply.reason), text);
  return { ok: false, text };
}
