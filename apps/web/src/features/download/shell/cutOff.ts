import type { Scheduler } from '@features/download/ports/downloadPorts';

const CUT_OFF_AFTER_MS = 3_000;

interface CutOffDeps {
  readonly scheduler: Scheduler;
  readonly onChange: (isCutOff: boolean) => void;
}

interface CutOff {
  readonly streamDown: () => void;
  readonly streamLive: () => void;
}

export function createCutOff({ scheduler, onChange }: CutOffDeps): CutOff {
  let cancelWait: (() => void) | null = null;

  return {
    streamDown: () => {
      cancelWait ??= scheduler.after(CUT_OFF_AFTER_MS, () => {
        onChange(true);
      });
    },
    streamLive: () => {
      cancelWait?.();
      cancelWait = null;
      onChange(false);
    },
  };
}
