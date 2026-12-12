import type { Attempt } from '@features/account/core/attempt';
import { authFailureText } from '@features/account/core/authText';
import { causeOfReason } from '@features/account/core/failureCause';
import type { OAuthArea } from '@features/account/ports/accountFlows';
import type { OAuthJourneyStore } from '@features/account/ports/oauthJourneyStore';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, recordFailure } from '@features/account/shell/deps';
import { strings } from '@generated/strings';
import type { Journey } from '@shared/telemetry';
import { endOauthFinished } from '@shared/telemetry';
import { wallNow } from '@shared/timing';

export async function attemptOAuthStart(
  deps: AccountDeps,
  store: OAuthJourneyStore,
  journey: Journey<'oauth_started'>,
  area: OAuthArea,
): Promise<Attempt<null>> {
  const { source, telemetry } = deps;
  await store.save({ correlationId: journey.correlationId, startedAtWallMs: wallNow() });
  const reply = await source.startOAuth('google');
  if (reply.ok) return { ok: true, done: null };
  await store.take();
  emit(
    telemetry,
    endOauthFinished(journey, {
      signed_in: false,
      cancelled: false,
      failure_cause: 'browser_unavailable',
    }),
  );
  const text = authFailureText(reply.reason, strings.account.oauth.failed);
  recordFailure(telemetry, area, causeOfReason(reply.reason), text);
  return { ok: false, text };
}
