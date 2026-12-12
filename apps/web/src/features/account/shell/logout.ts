import type { SignOutJourneys } from '@features/account/ports/accountFlows';
import type { AccountDeps } from '@features/account/shell/deps';
import { emit, sinceMs, startedAt } from '@features/account/shell/deps';
import { resumeJourney } from '@features/account/shell/journeys';
import type { Telemetry } from '@shared/telemetry';
import {
  beginSignoutConfirmed,
  endSignedOutScreenShown,
  endSignoutFinished,
} from '@shared/telemetry';
import { settleWithin } from '@shared/timing';

const SIGN_OUT_FLUSH_MS = 2000;

export function beginSignOut(telemetry: Telemetry): SignOutJourneys {
  const started = beginSignoutConfirmed(telemetry.journeyEnv);
  telemetry.record(started.event);
  void telemetry.flush();
  return {
    screen: started.journey,
    finish: resumeJourney(
      'signout_confirmed',
      telemetry.journeyEnv,
      started.journey.correlationId,
      0,
    ),
  };
}

export async function attemptSignOut(
  deps: AccountDeps,
  journeys: SignOutJourneys,
): Promise<boolean> {
  const { source, telemetry } = deps;
  const serverStartedAt = startedAt(telemetry);
  let serverLogoutMs = 0;
  let localStartedAt = serverStartedAt;
  try {
    const reply = await source.signOut({
      beforeLocalEnd: async () => {
        serverLogoutMs = sinceMs(telemetry, serverStartedAt);
        emit(telemetry, endSignoutFinished(journeys.finish, { signed_out: true }));
        await settleWithin(telemetry.flush(), SIGN_OUT_FLUSH_MS);
        localStartedAt = startedAt(telemetry);
      },
    });
    if (reply.error !== null) {
      emit(telemetry, endSignoutFinished(journeys.finish, { signed_out: false }));
      return false;
    }
  } catch (error) {
    emit(telemetry, endSignoutFinished(journeys.finish, { signed_out: false }));
    throw error;
  }
  emit(
    telemetry,
    endSignedOutScreenShown(journeys.screen, {
      server_logout_ms: serverLogoutMs,
      clear_local_data_ms: sinceMs(telemetry, localStartedAt),
    }),
  );
  return true;
}
