import type { Attempt } from '@features/account/core/attempt';
import { authFailureLines, authFailureText } from '@features/account/core/authText';
import { causeOfReason } from '@features/account/core/failureCause';
import type { SignUpOutcome } from '@features/account/ports/accountFlows';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure, sinceMs, startedAt } from '@features/account/shell/deps';
import { strings } from '@generated/strings';
import type { Credentials, SignUpFailureReason } from '@shared/auth';
import type { Journey } from '@shared/telemetry';
import { beginMailRequestSent, endMailHandoffReported, endSignupResult } from '@shared/telemetry';

const MAIL_NOT_ACCEPTED: ReadonlySet<SignUpFailureReason> = new Set([
  'network',
  'too_many_attempts',
  'unknown',
]);

export async function attemptSignUp(
  deps: AccountDeps,
  journey: Journey<'signup_submitted'>,
  credentials: Credentials,
): Promise<Attempt<SignUpOutcome>> {
  const { source, telemetry } = deps;
  const mail = beginMailRequestSent(telemetry.journeyEnv);
  telemetry.record(mail.event);
  const requestStartedAt = startedAt(telemetry);
  const reply = await source.signUp(credentials);
  const requestMs = sinceMs(telemetry, requestStartedAt);
  if (reply.ok) {
    emit(telemetry, endMailHandoffReported(mail.journey, { accepted: true }));
    emit(telemetry, endSignupResult(journey, { signup_request_ms: requestMs }));
    return { ok: true, done: reply.outcome };
  }
  if (MAIL_NOT_ACCEPTED.has(reply.reason)) {
    emit(telemetry, endMailHandoffReported(mail.journey, { accepted: false }));
  }
  const text = authFailureText(reply.reason, strings.account.signUp.failed, reply.weakReasons);
  recordFailure(telemetry, 'signup', causeOfReason(reply.reason), text);
  return { ok: false, text, lines: authFailureLines(reply.reason, reply.weakReasons) };
}
