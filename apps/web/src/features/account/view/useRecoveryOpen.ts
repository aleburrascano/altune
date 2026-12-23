import { isRecoveryOpen, recoveryRemainingMs } from '@features/account/core/recoveryWindow';
import { startLifetime } from '@shared/lifetime';
import { wallNow } from '@shared/timing';
import { useEffect, useState } from 'react';

export function useRecoveryOpen(state: unknown): boolean {
  const [now, setNow] = useState(wallNow);
  const remaining = recoveryRemainingMs(state, now);
  useEffect(() => {
    if (remaining <= 0) return;
    const life = startLifetime<'close'>();
    life.after('close', remaining, () => {
      setNow(wallNow());
    });
    return life.end;
  }, [remaining]);
  return isRecoveryOpen(state, now);
}
