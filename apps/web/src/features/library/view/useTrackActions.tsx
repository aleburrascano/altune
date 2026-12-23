import { playableOf, queueFrom, trackLabel, warmableIds } from '@features/library/core/display';
import { isTrackGone } from '@features/library/core/errors';
import { libraryKeys } from '@features/library/core/queries';
import type { LibraryTrack, QueueRequest } from '@features/library/core/types';
import { AddToPlaylistSheet } from '@features/library/view/AddToPlaylistSheet';
import { DetailsSheet } from '@features/library/view/DetailsSheet';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import type { RetryRefusal } from '@features/library/view/RetryRefusals';
import { SetNumberDialog } from '@features/library/view/SetNumberDialog';
import type { TrackRowActions } from '@features/library/view/TrackRows';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { warn } from '@shared/log';
import type { ActionName } from '@shared/telemetry';
import { beginRetryTapped, holdStarted, useTelemetry } from '@shared/telemetry';
import type { FailedText } from '@shared/ui';
import { ConfirmDialog, failureReason } from '@shared/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useEffect, useMemo, useRef, useState } from 'react';

const NO_IDS: readonly string[] = [];
const NO_REFUSALS: readonly RetryRefusal[] = [];

export interface DangerAction {
  readonly action: ActionName;
  readonly cancelAction: ActionName;
  readonly openAction: ActionName;
  readonly label: string;
  readonly title: string;
  readonly confirmLabel: string;
  readonly messageFor: (track: LibraryTrack) => string;
  readonly failed: FailedText;
  readonly run: (track: LibraryTrack) => Promise<string | null>;
}

interface RenumberRequest {
  readonly track: LibraryTrack;
  readonly trackNumber: number;
}

interface ReacquireRun {
  readonly error: Error | null;
  readonly variables: LibraryTrack | undefined;
}

function reacquireFailure(run: ReacquireRun | null): string | null {
  if (run === null || run.error === null || run.variables === undefined) return null;
  return strings.library.track.reacquireNamed.failed({
    title: run.variables.title,
    reason: failureReason(failureKindOf(run.error)),
  });
}

export interface TrackActions {
  readonly rows: TrackRowActions;
  readonly overlay: ReactNode;
  readonly failure: string | null;
  readonly refusals: readonly RetryRefusal[];
  readonly notice: string | null;
}

export function useDeleteDanger(): DangerAction {
  const { library } = useLibraryPorts();
  return {
    action: 'library-browse.track.delete',
    cancelAction: 'library-browse.track-delete.cancel',
    openAction: 'library-browse.track-delete.open',
    label: strings.library.delete.action,
    title: strings.library.track.delete.title,
    confirmLabel: strings.library.delete.action,
    messageFor: (track) => strings.library.track.delete.confirm({ track: trackLabel(track) }),
    failed: strings.library.track.delete.failed,
    run: async (track) => {
      try {
        await library.deleteTrack(track.id);
      } catch (error) {
        if (!isTrackGone(error)) throw error;
        warn('[library] deleted a track that was already gone', error);
      }
      return null;
    },
  };
}

interface InFlight {
  readonly enter: (key: string) => boolean;
  readonly leave: (key: string) => void;
}

function useInFlight(): InFlight {
  const held = useRef(new Set<string>());
  return {
    enter: (key) => {
      if (held.current.has(key)) return false;
      held.current.add(key);
      return true;
    },
    leave: (key) => {
      held.current.delete(key);
    },
  };
}

export function useTrackActions(
  tracks: readonly LibraryTrack[],
  danger: DangerAction,
): TrackActions {
  const { library, downloads, playback } = useLibraryPorts();
  const client = useQueryClient();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const inFlight = useInFlight();
  const [notice, setNotice] = useState<string | null>(null);
  const [retrying, setRetrying] = useState(NO_IDS);
  const [refusals, setRefusals] = useState(NO_REFUSALS);
  const [reacquiring, setReacquiring] = useState(NO_IDS);
  const [numbering, setNumbering] = useState<LibraryTrack | null>(null);
  const [asked, setAsked] = useState<LibraryTrack | null>(null);
  const [adding, setAdding] = useState<LibraryTrack | null>(null);
  const [detailing, setDetailing] = useState<LibraryTrack | null>(null);

  const warmIds = useMemo(() => warmableIds(tracks), [tracks]);
  useEffect(() => {
    if (warmIds.length > 0) playback.warm(warmIds);
  }, [playback, warmIds]);

  function queueTrack(where: QueueRequest['where'], track: LibraryTrack): void {
    const playable = playableOf(track);
    if (playable !== null) setNotice(playback.queue({ where, track: playable }).notice);
  }

  function refresh(): Promise<void> {
    return client.invalidateQueries({ queryKey: libraryKeys.all });
  }

  const retry = useMutation({
    mutationFn: (track: LibraryTrack) => downloads.retry(track.id),
    onMutate: (track) => {
      setRetrying((ids) => [...ids, track.id]);
      setRefusals((shown) => shown.filter(({ trackId }) => trackId !== track.id));
    },
    onSuccess: (answer, { id: trackId, title }) => {
      if (answer.kind === 'started') return;
      const text = strings.download.retry.named.failed({ title, reason: answer.why });
      setRefusals((shown) => [...shown, { trackId, text }]);
    },
    onSettled: async (answer, _error, track) => {
      const refreshed = refresh();
      if (answer?.kind === 'refused' && answer.isGone) await refreshed;
      inFlight.leave(`retry:${track.id}`);
      setRetrying((ids) => ids.filter((id) => id !== track.id));
      await refreshed;
    },
  });

  const reacquire = useMutation({
    mutationFn: (track: LibraryTrack) => library.reacquire(track.id),
    onMutate: (track) => {
      setReacquiring((ids) => [...ids, track.id]);
    },
    onSettled: async (_reply, _error, track) => {
      inFlight.leave(`reacquire:${track.id}`);
      setReacquiring((ids) => ids.filter((id) => id !== track.id));
      await refresh();
    },
  });

  const renumber = useMutation({
    mutationFn: ({ track, trackNumber }: RenumberRequest) =>
      library.setTrackNumber(track.id, trackNumber),
    onSuccess: () => {
      setNumbering(null);
    },
    onSettled: () => {
      inFlight.leave('renumber');
      return refresh();
    },
  });

  const remove = useMutation({
    mutationFn: (track: LibraryTrack) => danger.run(track),
    onSuccess: (done) => {
      setAsked(null);
      setNotice(done);
    },
    onSettled: () => {
      inFlight.leave('remove');
      return refresh();
    },
  });

  const rows: TrackRowActions = {
    play: (track) => {
      setNotice(playback.play({ kind: 'library', tracks: queueFrom(tracks, track.id) }).notice);
    },
    queueNext: (track) => {
      queueTrack('next', track);
    },
    queueLast: (track) => {
      queueTrack('last', track);
    },
    retry: (track) => {
      if (!inFlight.enter(`retry:${track.id}`)) return;
      perform(
        'acquisition.track.retry',
        holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), track.id),
      );
      retry.mutate(track);
    },
    isRetrying: (track) => retrying.includes(track.id),
    reacquire: (track) => {
      if (!inFlight.enter(`reacquire:${track.id}`)) return;
      perform('library-browse.track.reacquire');
      reacquire.mutate(track);
    },
    isReacquiring: (track) => reacquiring.includes(track.id),
    editNumber: (track) => {
      renumber.reset();
      setNumbering(track);
    },
    addToPlaylist: setAdding,
    showDetails: setDetailing,
    dangerOpenAction: danger.openAction,
    dangerLabel: danger.label,
    askDanger: (track) => {
      remove.reset();
      setAsked(track);
    },
  };

  const overlay = (
    <>
      {asked !== null && (
        <ConfirmDialog
          title={danger.title}
          message={danger.messageFor(asked)}
          confirmLabel={danger.confirmLabel}
          busy={remove.isPending}
          failure={
            remove.isError
              ? danger.failed({ reason: failureReason(failureKindOf(remove.error)) })
              : null
          }
          confirmAction={danger.action}
          cancelAction={danger.cancelAction}
          onConfirm={() => {
            if (!inFlight.enter('remove')) return;
            remove.mutate(asked);
          }}
          onClose={() => {
            setAsked(null);
          }}
        />
      )}
      {numbering !== null && (
        <SetNumberDialog
          subject={trackLabel(numbering)}
          initial={numbering.trackNumber}
          busy={renumber.isPending}
          failure={
            renumber.isError
              ? strings.library.track.numberNamed.failed({
                  title: numbering.title,
                  reason: failureReason(failureKindOf(renumber.error)),
                })
              : null
          }
          onSubmit={(trackNumber) => {
            if (!inFlight.enter('renumber')) return;
            perform('library-browse.track-number.save');
            renumber.mutate({ track: numbering, trackNumber });
          }}
          onClose={() => {
            setNumbering(null);
          }}
        />
      )}
      {detailing !== null && (
        <DetailsSheet
          track={detailing}
          onClose={() => {
            setDetailing(null);
          }}
        />
      )}
      {adding !== null && (
        <AddToPlaylistSheet
          trackIds={[adding.id]}
          label={trackLabel(adding)}
          onClose={() => {
            setAdding(null);
          }}
        />
      )}
    </>
  );

  return {
    rows,
    overlay,
    failure: reacquireFailure(reacquire.isError ? reacquire : null),
    refusals,
    notice,
  };
}
