import { warn } from '@shared/log';
import { createHealthTally, type Telemetry } from '@shared/telemetry';

const HEALTH_KEYS = ['signin_ok'] as const;

type HealthKey = (typeof HEALTH_KEYS)[number];

export interface SignInHealth {
  recordSignInOk(): void;
  flush(): void;
}

export function createSignInHealth(
  telemetry: Pick<Telemetry, 'recordEvent' | 'onBackground'>,
): SignInHealth {
  const health = createHealthTally<HealthKey>({
    telemetry,
    eventType: 'playback_health',
    keys: HEALTH_KEYS,
    onFlushFailure: (error: unknown) => {
      warn('[auth] sign-in health flush failed', { error });
    },
  });
  return { recordSignInOk: () => health.count('signin_ok'), flush: health.flush };
}
