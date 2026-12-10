import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { TrackResponse } from '@shared/catalog';
import { useState } from 'react';
import type { ContextMenuItem, MenuAnchor } from '@shared/ui';
import { useLibraryOffline } from '@features/library/view/library/useOffline';
import type { ShowFailure } from '@features/library/core/errors';
import { useReacquireTrack } from '@features/library/view/useRetryAcquisition';
import { buildTrackMenuItems, type DangerAction } from '@features/library/view/trackMenuItems';

interface TrackAction {
  track: TrackResponse;
  anchor: MenuAnchor;
}

export interface TrackMenuOptions {
  queue: LibraryQueueControls;
  onViewDetails: (track: TrackResponse) => void;
  onAddTrackToPlaylist?: (track: TrackResponse) => void;
  trackDanger: (track: TrackResponse) => DangerAction;
  showFailure: ShowFailure;
}

export interface TrackMenuController {
  onTrackMore: (track: TrackResponse, anchor: MenuAnchor) => void;
  trackAction: TrackAction | null;
  closeTrackMenu: () => void;
  trackMenuItems: (track: TrackResponse) => ContextMenuItem[];
}

function useTrackActionState(): Omit<TrackMenuController, 'trackMenuItems'> {
  const [trackAction, setTrackAction] = useState<TrackAction | null>(null);
  function onTrackMore(track: TrackResponse, anchor: MenuAnchor) {
    setTrackAction({ track, anchor });
  }
  function closeTrackMenu() {
    setTrackAction(null);
  }
  return { onTrackMore, trackAction, closeTrackMenu };
}

function reacquireActions(track: TrackResponse, reacquire: ReturnType<typeof useReacquireTrack>) {
  return {
    onReacquire: () => reacquire.mutate(track.id),
    reacquiring: reacquire.isInFlight(track.id),
  };
}

function trackMenuActions(track: TrackResponse, opts: TrackMenuOptions) {
  return {
    queue: opts.queue,
    onViewDetails: () => opts.onViewDetails(track),
    ...(opts.onAddTrackToPlaylist
      ? { onAddToPlaylist: () => opts.onAddTrackToPlaylist?.(track) }
      : undefined),
    danger: opts.trackDanger(track),
    showFailure: opts.showFailure,
  };
}

function useTrackMenuItems(opts: TrackMenuOptions): TrackMenuController['trackMenuItems'] {
  const reacquire = useReacquireTrack();
  const offline = useLibraryOffline();
  return (track) =>
    buildTrackMenuItems(track, {
      offline,
      ...reacquireActions(track, reacquire),
      ...trackMenuActions(track, opts),
    });
}

export function useTrackMenu(opts: TrackMenuOptions): TrackMenuController {
  const trackMenuItems = useTrackMenuItems(opts);
  return { ...useTrackActionState(), trackMenuItems };
}
