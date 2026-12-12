import type { FailureArea, FailureCause } from '@features/account/core/failureCause';
import { causeOfShownText } from '@features/account/core/failureCause';
import type { AuthSource } from '@shared/auth';
import type { BuiltEvent, Telemetry } from '@shared/telemetry';
import { buildFailureShown } from '@shared/telemetry';

export interface AccountDeps {
  readonly source: AuthSource;
  readonly telemetry: Telemetry;
}

export function emit(telemetry: Telemetry, event: BuiltEvent | undefined): void {
  if (event !== undefined) telemetry.record(event);
}

export function startedAt(telemetry: Telemetry): number {
  return telemetry.journeyEnv.nowMs();
}

export function sinceMs(telemetry: Telemetry, from: number): number {
  return Math.max(0, Math.round(telemetry.journeyEnv.nowMs() - from));
}

export function recordFailure(
  telemetry: Telemetry,
  area: FailureArea,
  cause: FailureCause,
  shownText: string,
): void {
  telemetry.record(
    buildFailureShown({
      area,
      cause,
      reason_matches_cause: causeOfShownText(shownText) === cause,
    }),
  );
}
