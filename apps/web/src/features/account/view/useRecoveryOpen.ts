import { useEffect, useState } from 'react';
import { isRecoveryOpen, recoveryRemainingMs } from '@features/account/core/recoveryWindow';
import { wallNow } from '@shared/timing';

export function useRecoveryOpen(state: unknown): boolean {
  const [now, setNow] = useState(wallNow);
  const remaining = recoveryRemainingMs(state, now);
  useEffect(() => {
    if (remaining <= 0) return;
    const timer = setTimeout(() => {
      setNow(wallNow());
    }, remaining);
    return () => {
      clearTimeout(timer);
    };
  }, [remaining]);
  return isRecoveryOpen(state, now);
}
