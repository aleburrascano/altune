import type { ClientEventType, JourneyEnv } from '@shared/telemetry';
import { Journey } from '@shared/telemetry';

export function resumeJourney<Start extends ClientEventType>(
  start: Start,
  env: JourneyEnv,
  correlationId: string,
  elapsedMs: number,
): Journey<Start> {
  let claimed = false;
  const shifted: JourneyEnv = {
    newCorrelationId: env.newCorrelationId,
    nowMs: () => {
      const now = env.nowMs();
      if (claimed) return now;
      claimed = true;
      return now - Math.max(0, elapsedMs);
    },
  };
  return new Journey(start, shifted, correlationId);
}
