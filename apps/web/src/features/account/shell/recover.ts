import type { Attempt } from '@features/account/core/attempt';
import { authFailureText } from '@features/account/core/authText';
import { causeOfReason } from '@features/account/core/failureCause';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure, sinceMs, startedAt } from '@features/account/shell/deps';
import { strings } from '@generated/strings';
import type { Journey } from '@shared/telemetry';
import {
  beginMailRequestSent,
  endCheckEmailNoticeShown,
  endMailHandoffReported,
} from '@shared/telemetry';

export async function attemptRecover(
  deps: AccountDeps,
  journey: Journey<'recover_submitted'>,
  email: string,
): Promise<Attempt<null>> {
  const { source, telemetry } = deps;
  const mail = beginMailRequestSent(telemetry.journeyEnv);
  telemetry.record(mail.event);
  const requestStartedAt = startedAt(telemetry);
  const reply = await source.requestPasswordReset(email);
  const requestMs = sinceMs(telemetry, requestStartedAt);
  emit(telemetry, endMailHandoffReported(mail.journey, { accepted: reply.ok }));
  if (reply.ok) {
    emit(telemetry, endCheckEmailNoticeShown(journey, { recover_request_ms: requestMs }));
    return { ok: true, done: null };
  }
  const text = authFailureText(reply.reason, strings.account.resetRequest.failed);
  recordFailure(telemetry, 'recover', causeOfReason(reply.reason), text);
  return { ok: false, text };
}
