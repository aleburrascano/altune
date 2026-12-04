import { useStore } from 'zustand';

import type { TrackKey } from '@shared/catalog';

import type { RedactedPlaybackFailure } from '@features/playback/core/errors';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';

export function usePlaybackErrorFor(key: TrackKey | null): RedactedPlaybackFailure | null {
  const errors = usePlayerStores().error;
  const kind = useStore(errors, (s) => (key != null && s.key === key ? s.kind : null));
  const message = useStore(errors, (s) => (key != null && s.key === key ? s.message : null));

  return kind !== null && message !== null ? { kind, message } : null;
}
