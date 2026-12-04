import { useEffect, useRef, useState } from 'react';

interface SingleFlightActionOptions<T> {
  open: boolean;
  resolve: () => Promise<T[]>;
  onResolveError?: (error: unknown) => void;
  onClose: () => void;
}

interface SingleFlightAction<T> {
  resolving: boolean;
  run: (dispatch: (items: readonly T[]) => void) => Promise<void>;
  close: () => void;
  closeAfter: (delayMs: number, beforeClose: () => void) => void;
  cancelScheduledClose: () => void;
}

interface TimerRef {
  current: ReturnType<typeof setTimeout> | null;
}

function cancelTimer(timer: TimerRef): void {
  if (timer.current) {
    clearTimeout(timer.current);
    timer.current = null;
  }
}

async function finishAfter(work: () => Promise<void>, finish: () => void): Promise<void> {
  try {
    await work();
  } finally {
    finish();
  }
}

export function useSingleFlightAction<T>({
  open,
  resolve,
  onResolveError,
  onClose,
}: SingleFlightActionOptions<T>): SingleFlightAction<T> {
  const [resolving, setResolving] = useState(false);
  const dispatchedRef = useRef(false);
  const closedRef = useRef(false);
  const closeTimer: TimerRef = useRef(null);

  function cancelScheduledClose() {
    cancelTimer(closeTimer);
  }
  function close() {
    if (closedRef.current) return;
    closedRef.current = true;
    onClose();
  }
  useEffect(() => () => cancelTimer(closeTimer), []);
  useEffect(() => {
    if (!open) {
      dispatchedRef.current = false;
      closedRef.current = false;
    }
  }, [open]);

  function closeAfter(delayMs: number, beforeClose: () => void) {
    cancelScheduledClose();
    closeTimer.current = setTimeout(() => {
      closeTimer.current = null;
      beforeClose();
      close();
    }, delayMs);
  }

  function run(dispatch: (items: readonly T[]) => void): Promise<void> {
    if (dispatchedRef.current) return Promise.resolve();
    dispatchedRef.current = true;
    setResolving(true);
    return finishAfter(
      async () => {
        try {
          const items = await resolve();
          if (items.length > 0) {
            dispatchedRef.current = false;
            dispatch(items);
          }
        } catch (error) {
          onResolveError?.(error);
          close();
        }
      },
      () => setResolving(false),
    );
  }

  return { resolving, run, close, closeAfter, cancelScheduledClose };
}
