import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { failureKindOf } from '@shared/failure';
import { ActionMessages, ConfirmDialog, Loading, RetryNotice, failureText } from '@shared/ui';
import { playablesOf, playlistSummary, trackLabel } from '@features/library/core/display';
import { playlistOptions } from '@features/library/core/queries';
import { LIBRARY_PATH } from '@features/library/core/routes';
import type { PlaylistDetail } from '@features/library/core/types';
import { AddTracksDialog } from '@features/library/view/AddTracksDialog';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { PlayControls } from '@features/library/view/PlayControls';
import { TrackRows } from '@features/library/view/TrackRows';
import { useDeletePlaylist, useRenamePlaylist } from '@features/library/view/usePlaylistMutations';
import { useTrackActions } from '@features/library/view/useTrackActions';
import type { DangerAction } from '@features/library/view/useTrackActions';

type OpenDialog = 'rename' | 'delete' | 'add' | null;

interface PlaylistBodyProps {
  playlist: PlaylistDetail;
}

function useRemoveDanger(playlist: PlaylistDetail): DangerAction {
  const { playlists } = useLibraryPorts();
  return {
    label: 'Remove',
    title: 'Remove from playlist',
    confirmLabel: 'Remove',
    messageFor: (track) => `Remove ${trackLabel(track)} from ${playlist.name}?`,
    failureAction: 'remove the track',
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

  useEffect(() => {
    document.title = `${playlist.name} · Altune`;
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
          <button
            type="button"
            className="button"
            onClick={() => {
              setOpen('add');
            }}
          >
            Add tracks
          </button>
          <button
            type="button"
            className="button"
            onClick={() => {
              setOpen('rename');
            }}
          >
            Rename
          </button>
          <button
            type="button"
            className="button"
            onClick={() => {
              setOpen('delete');
            }}
          >
            Delete playlist
          </button>
        </div>
      </header>
      {playlist.tracks.length === 0 ? (
        <p className="muted">This playlist is empty. Add tracks from your library.</p>
      ) : (
        <TrackRows tracks={playlist.tracks} actions={actions.rows} />
      )}
      <ActionMessages failure={actions.failure} notice={playNotice ?? actions.notice} />
      {actions.overlay}
      {open === 'rename' && (
        <NameDialog
          title="Rename playlist"
          initial={playlist.name}
          submitLabel="Rename"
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
          title="Delete playlist"
          message={`Delete ${playlist.name}? The tracks stay in your library.`}
          confirmLabel="Delete playlist"
          busy={remove.busy}
          failure={remove.failure}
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
    <section aria-label="Playlist" className="grid gap-4">
      <Link to={LIBRARY_PATH} className="back-link">
        Back to library
      </Link>
      {query.isError && failureKindOf(query.error) === 'not-found' && (
        <p role="alert" className="alert">
          This playlist no longer exists.
        </p>
      )}
      {query.isError && failureKindOf(query.error) !== 'not-found' && (
        <RetryNotice
          text={failureText('load the playlist', failureKindOf(query.error))}
          onRetry={() => {
            void query.refetch();
          }}
        />
      )}
      {query.data === undefined ? (
        query.isPending && <Loading label="Loading the playlist…" />
      ) : (
        <PlaylistBody playlist={query.data} />
      )}
    </section>
  );
}
