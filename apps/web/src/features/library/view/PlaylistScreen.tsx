import { playablesOf, playlistSummary, trackLabel } from '@features/library/core/display';
import { movedIds } from '@features/library/core/playlistRules';
import { playlistOptions } from '@features/library/core/queries';
import { LIBRARY_PATH } from '@features/library/core/routes';
import type { PlaylistDetail } from '@features/library/core/types';
import { AddTracksDialog } from '@features/library/view/AddTracksDialog';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { PlayControls } from '@features/library/view/PlayControls';
import type { TrackRowActions } from '@features/library/view/TrackRows';
import { TrackRows } from '@features/library/view/TrackRows';
import {
  useDeletePlaylist,
  useRenamePlaylist,
  useReorderPlaylist,
} from '@features/library/view/usePlaylistMutations';
import type { DangerAction } from '@features/library/view/useTrackActions';
import { useTrackActions } from '@features/library/view/useTrackActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { ActionMessages, ConfirmDialog, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';

type OpenDialog = 'rename' | 'delete' | 'add' | null;

interface PlaylistBodyProps {
  playlist: PlaylistDetail;
}

function useRemoveDanger(playlist: PlaylistDetail): DangerAction {
  const { playlists } = useLibraryPorts();
  return {
    action: 'playlists.track.remove',
    cancelAction: 'playlists.track-remove.cancel',
    openAction: 'playlists.track-remove.open',
    label: strings.library.playlist.removeTrack.action,
    labelFor: (track) => strings.library.playlist.removeTrack.label({ title: track.title }),
    title: strings.library.playlist.removeTrack.title,
    confirmLabel: strings.library.playlist.removeTrack.action,
    messageFor: (track) =>
      strings.library.playlist.removeTrack.confirm({
        track: trackLabel(track),
        playlist: playlist.name,
      }),
    failed: strings.library.playlist.removeTrack.failed,
    run: (track) => playlists.removeTracks(playlist.id, [track.id]),
  };
}

function PlaylistBody({ playlist }: PlaylistBodyProps) {
  const navigate = useNavigate();
  const { playback } = useLibraryPorts();
  const [open, setOpen] = useState<OpenDialog>(null);
  const [playNotice, setPlayNotice] = useState<string | null>(null);
  const rename = useRenamePlaylist();
  const remove = useDeletePlaylist();
  const actions = useTrackActions(playlist.tracks, useRemoveDanger(playlist));
  const reorder = useReorderPlaylist(playlist.name);
  const ids = playlist.tracks.map((track) => track.id);
  const rows: TrackRowActions = {
    ...actions.rows,
    move: {
      busy: reorder.busy,
      canMove: (track, step) => movedIds(ids, track.id, step) !== null,
      move: (track, step) => {
        const trackIds = movedIds(ids, track.id, step);
        if (trackIds === null) return;
        reorder.run({ playlistId: playlist.id, trackIds }, () => undefined);
      },
    },
  };

  useEffect(() => {
    document.title = strings.library.document.title({ title: playlist.name });
  }, [playlist.name]);

  function close(): void {
    rename.reset();
    remove.reset();
    setOpen(null);
  }

  return (
    <div className="grid gap-4">
      <header className="grid gap-2">
        <h1>{playlist.name}</h1>
        <p className="muted">
          {playlistSummary(playlist.trackCount, playlist.totalDurationSeconds)}
        </p>
        <div className="hit-controls">
          {playlist.tracks.length > 0 && (
            <PlayControls
              busy={false}
              onPlayAll={() => {
                setPlayNotice(
                  playback.play({ kind: 'library', tracks: playablesOf(playlist.tracks) }).notice,
                );
              }}
              onShuffle={() => {
                setPlayNotice(
                  playback.shuffle({ kind: 'library', tracks: playablesOf(playlist.tracks) })
                    .notice,
                );
              }}
            />
          )}
          <ActionButton
            action="playlists.add-tracks.open"
            className="button"
            onAct={() => {
              setOpen('add');
            }}
          >
            {strings.library.playlist.addTracks.action}
          </ActionButton>
          <ActionButton
            action="playlists.rename.open"
            className="button"
            onAct={() => {
              setOpen('rename');
            }}
          >
            {strings.library.playlist.rename.action}
          </ActionButton>
          <ActionButton
            action="playlists.delete.open"
            className="button"
            onAct={() => {
              setOpen('delete');
            }}
          >
            {strings.library.playlist.delete.action}
          </ActionButton>
        </div>
      </header>
      {playlist.tracks.length === 0 ? (
        <p className="muted">{strings.library.playlist.empty}</p>
      ) : (
        <TrackRows tracks={playlist.tracks} actions={rows} />
      )}
      <ActionMessages
        failure={reorder.failure ?? actions.failure}
        notice={playNotice ?? actions.notice}
      />
      {actions.overlay}
      {open === 'rename' && (
        <NameDialog
          title={strings.library.playlist.rename.title}
          initial={playlist.name}
          submitLabel={strings.library.playlist.rename.action}
          busy={rename.busy}
          failure={rename.failure}
          onSubmit={(name) => {
            rename.run({ playlistId: playlist.id, name }, close);
          }}
          onClose={close}
        />
      )}
      {open === 'delete' && (
        <ConfirmDialog
          title={strings.library.playlist.delete.title}
          message={strings.library.playlist.delete.confirm({ name: playlist.name })}
          confirmLabel={strings.library.playlist.delete.action}
          busy={remove.busy}
          failure={remove.failure}
          confirmAction="playlists.delete"
          cancelAction="playlists.delete.cancel"
          onConfirm={() => {
            remove.run(playlist.id, () => {
              void navigate(LIBRARY_PATH, { replace: true });
            });
          }}
          onClose={close}
        />
      )}
      {open === 'add' && <AddTracksDialog playlist={playlist} onClose={close} />}
    </div>
  );
}

export function PlaylistScreen() {
  const { playlistId } = useParams();
  const { playlists } = useLibraryPorts();
  const query = useQuery({
    ...playlistOptions(playlists, playlistId ?? ''),
    enabled: playlistId !== undefined,
  });

  return (
    <section aria-label={strings.library.playlist.screen.label} className="grid gap-4">
      <Link to={LIBRARY_PATH} className="back-link">
        {strings.library.backToLibrary.action}
      </Link>
      {query.isError && failureKindOf(query.error) === 'not-found' && (
        <p role="alert" className="alert">
          {strings.library.playlist.gone.failed}
        </p>
      )}
      {query.isError && failureKindOf(query.error) !== 'not-found' && (
        <RetryNotice
          text={strings.library.playlist.load.failed({
            reason: failureReason(failureKindOf(query.error)),
          })}
          action="playlists.load.retry"
          onRetry={() => {
            void query.refetch();
          }}
        />
      )}
      {query.data === undefined ? (
        query.isPending && <Loading label={strings.library.playlist.loading.status} />
      ) : (
        <PlaylistBody playlist={query.data} />
      )}
    </section>
  );
}
