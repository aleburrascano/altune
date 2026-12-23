import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';

const CUT_OFF_AFTER_MS = 3_000;

interface CutOffDeps {
  readonly scheduler?: Scheduler | undefined;
  readonly onChange: (isCutOff: boolean) => void;
}

interface CutOff {
  readonly streamDown: () => void;
  readonly streamLive: () => void;
}

export function createCutOff({ scheduler, onChange }: CutOffDeps): CutOff {
  const life = startLifetime<'notice'>(scheduler);
  let isDown = false;

  return {
    streamDown: () => {
      if (isDown) return;
      isDown = true;
      life.after('notice', CUT_OFF_AFTER_MS, () => {
        onChange(true);
      });
    },
    streamLive: () => {
      isDown = false;
      life.stop('notice');
      onChange(false);
    },
  };
}
