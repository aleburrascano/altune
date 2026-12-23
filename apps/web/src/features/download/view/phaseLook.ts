import type { Phase } from '@features/download/core/phase';
import type { IconName } from '@shared/icons';

interface PhaseLook {
  readonly tone: 'ok' | 'bad' | 'busy';
  readonly icon: IconName;
}

export const PHASE_LOOK: Readonly<Record<Phase, PhaseLook>> = {
  finding: { tone: 'busy', icon: 'download' },
  downloading: { tone: 'busy', icon: 'download' },
  finishing: { tone: 'busy', icon: 'download' },
  done: { tone: 'ok', icon: 'checkCircle' },
  failed: { tone: 'bad', icon: 'errorCircle' },
  retrying: { tone: 'bad', icon: 'errorCircle' },
};
