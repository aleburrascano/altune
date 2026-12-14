import type { Attempt } from '@features/account/core/attempt';
import { authFailureLines, authFailureText } from '@features/account/core/authText';
import { causeOfReason } from '@features/account/core/failureCause';
import { revokeOtherSessions } from '@features/account/core/revokeOthers';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure, sinceMs, startedAt } from '@features/account/shell/deps';
import { strings } from '@generated/strings';
import type { Journey } from '@shared/telemetry';
import {
  beginPasswordUpdated,
  endOthersRevokeFinished,
  endSessionEstablished,
} from '@shared/telemetry';

export async function attemptResetPassword(
  deps: AccountDeps,
  journey: Journey<'password_submitted'>,
  password: string,
): Promise<Attempt<boolean>> {
  const { source, telemetry } = deps;
  const requestStartedAt = startedAt(telemetry);
  const reply = await source.updatePassword(password);
  const updateMs = sinceMs(telemetry, requestStartedAt);
  if (!reply.ok) {
    const text = authFailureText(
      reply.reason,
      strings.account.newPassword.failed,
      reply.weakReasons,
    );
    recordFailure(telemetry, 'recover', causeOfReason(reply.reason), text);
    return { ok: false, text, lines: authFailureLines(reply.reason, reply.weakReasons) };
  }
  emit(telemetry, endSessionEstablished(journey, { update_request_ms: updateMs }));
  const updated = beginPasswordUpdated(telemetry.journeyEnv);
  telemetry.record(updated.event);
  const revoked = await revokeOtherSessions(source);
  emit(telemetry, endOthersRevokeFinished(updated.journey, { others_revoked: revoked }));
  return { ok: true, done: revoked };
}
