import { useMemo } from 'react';
import { useStore } from 'zustand';

import type { TrackKey } from '@shared/playback';

import type { RedactedPlaybackFailure } from '@features/player/core/errors';
import { usePlayerStores } from '@features/player/view/PlayerProvider';

export function usePlaybackErrorFor(key: TrackKey | null): RedactedPlaybackFailure | null {
  const errors = usePlayerStores().error;
  const kind = useStore(errors, (s) => (key != null && s.key === key ? s.kind : null));
  const message = useStore(errors, (s) => (key != null && s.key === key ? s.message : null));

  return useMemo(
    () => (kind !== null && message !== null ? { kind, message } : null),
    [kind, message],
  );
}
