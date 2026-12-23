import {
  playablesOf,
  playlistDates,
  playlistSummary,
  trackLabel,
} from '@features/library/core/display';
import { movedIds } from '@features/library/core/playlistRules';
import { playlistOptions } from '@features/library/core/queries';
import { LIBRARY_PATH } from '@features/library/core/routes';
import type { PlaylistDetail } from '@features/library/core/types';
import { AddTracksDialog } from '@features/library/view/AddTracksDialog';
import { BackLink } from '@features/library/view/BackLink';
import { Cover } from '@features/library/view/Cover';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NameDialog } from '@features/library/view/NameDialog';
import { PlayControls } from '@features/library/view/PlayControls';
import { RetryRefusals } from '@features/library/view/RetryRefusals';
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
import { Icon } from '@shared/icons';
import {
  ActionMessages,
  ConfirmDialog,
  EmptyState,
  failureReason,
  Loading,
  Menu,
  MenuItem,
  Notice,
  RetryNotice,
} from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';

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
    title: strings.library.playlist.removeTrack.title,
    confirmLabel: strings.library.playlist.removeTrack.action,
    messageFor: (track) =>
      strings.library.playlist.removeTrack.confirm({
        track: trackLabel(track),
        playlist: playlist.name,
      }),
    failed: strings.library.playlist.removeTrack.failed,
    run: async (track) =>
      strings.library.playlist.removeTrack.done.status({
        count: await playlists.removeTracks(playlist.id, [track.id]),
        playlist: playlist.name,
      }),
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

  const cover = (
    <Cover
      imageUrls={playlist.artworkUrls}
      label={playlist.name}
      shape="square"
      icon="playlist"
      size="cover"
    />
  );
  const hasTracks = playlist.tracks.length > 0;
  return (
    <div className="stack">
      <div className="detail">
        {cover}
        <div className="detail-body">
          <p className="eyebrow">{strings.library.playlist.screen.label}</p>
          <h1>{playlist.name}</h1>
          <p className="meta num">
            {playlistSummary(playlist.trackCount, playlist.totalDurationSeconds)}
          </p>
          <p className="meta num">{playlistDates(playlist)}</p>
          <div className="detail-actions">
            {hasTracks && (
              <PlayControls
                busy={false}
                primary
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
              className={hasTracks ? 'btn' : 'btn btn-primary'}
              onAct={() => {
                setOpen('add');
              }}
            >
              <Icon name="add" size={18} />
              {strings.library.playlist.addTracks.action}
            </ActionButton>
            <Menu
              label={strings.library.playlist.menu.label({ name: playlist.name })}
              action="playlists.menu.open"
            >
              {(closeMenu) => (
                <>
                  <MenuItem
                    action="playlists.rename.open"
                    icon="rename"
                    onAct={() => {
                      closeMenu();
                      setOpen('rename');
                    }}
                  >
                    {strings.library.playlist.rename.action}
                  </MenuItem>
                  <hr />
                  <MenuItem
                    danger
                    action="playlists.delete.open"
                    icon="delete"
                    onAct={() => {
                      closeMenu();
                      setOpen('delete');
                    }}
                  >
                    {strings.library.playlist.delete.action}
                  </MenuItem>
                </>
              )}
            </Menu>
          </div>
        </div>
      </div>
      {hasTracks ? (
        <TrackRows tracks={playlist.tracks} actions={rows} numbering="position" />
      ) : (
        <EmptyState>{strings.library.playlist.empty}</EmptyState>
      )}
      <RetryRefusals refusals={actions.refusals} />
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
    <section aria-label={strings.library.playlist.screen.label} className="stack">
      <BackLink to={LIBRARY_PATH}>{strings.library.backToLibrary.action}</BackLink>
      {query.isError && failureKindOf(query.error) === 'not-found' && (
        <Notice kind="bad">{strings.library.playlist.gone.failed}</Notice>
      )}
      {query.isError && failureKindOf(query.error) !== 'not-found' && (
        <RetryNotice
          text={strings.library.playlist.load.failed({
            reason: failureReason(failureKindOf(query.error)),
          })}
          action="playlists.load.retry"
          error={query.error}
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
