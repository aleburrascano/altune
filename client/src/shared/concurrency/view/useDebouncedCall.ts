import { useEffect, useRef } from 'react';

type DebouncedCall = {
  schedule: (run: () => void) => void;
  cancel: () => void;
};

type TimerRef = { current: ReturnType<typeof setTimeout> | null };

function clearPending(timer: TimerRef): void {
  if (timer.current !== null) clearTimeout(timer.current);
  timer.current = null;
}

export function useDebouncedCall(delayMs: number): DebouncedCall {
  const timer: TimerRef = useRef(null);

  function cancel(): void {
    clearPending(timer);
  }

  function schedule(run: () => void): void {
    cancel();
    timer.current = setTimeout(() => {
      timer.current = null;
      run();
    }, delayMs);
  }

  useEffect(() => () => clearPending(timer), []);

  return { schedule, cancel };
}
