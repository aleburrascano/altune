import { sheetPlaylistsOptions } from '@features/library/core/queries';
import { playlistPath } from '@features/library/core/routes';
import type { Playlist } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { NewPlaylistDialog } from '@features/library/view/NewPlaylistDialog';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import { failureReason, RetryNotice, Thumb } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { NavLink } from 'react-router-dom';

const ADD_ICON_SIZE_PX = 20;

interface PlaylistLinksProps {
  items: readonly Playlist[];
}

function PlaylistLinks({ items }: PlaylistLinksProps) {
  if (items.length === 0) return <p className="muted caption">{strings.library.playlists.empty}</p>;
  return (
    <div className="rail-scroll">
      {items.map((playlist) => (
        <NavLink key={playlist.id} to={playlistPath(playlist)} className="rail-item">
          <Thumb url={playlist.artworkUrls[0] ?? null} round="square" placeholder="playlist" />
          <span className="ellipsis">{playlist.name}</span>
        </NavLink>
      ))}
    </div>
  );
}

export function RailPlaylists() {
  const { playlists } = useLibraryPorts();
  const list = useQuery(sheetPlaylistsOptions(playlists));
  const [creating, setCreating] = useState(false);
  const titleId = useId();

  return (
    <section className="rail-group" aria-labelledby={titleId}>
      <header>
        <h2 className="kicker" id={titleId}>
          {strings.library.chip.playlists.title}
        </h2>
        <ActionButton
          action="playlists.new.open"
          className="icon-btn"
          aria-label={strings.library.playlist.new.action}
          onAct={() => {
            setCreating(true);
          }}
        >
          <Icon name="add" size={ADD_ICON_SIZE_PX} />
        </ActionButton>
      </header>
      {list.status === 'pending' && (
        <p role="status" aria-busy="true" className="muted caption">
          {strings.library.addToPlaylist.loading.status}
        </p>
      )}
      {list.status === 'error' && (
        <RetryNotice
          action="library-browse.playlists.retry"
          error={list.error}
          text={strings.library.playlists.failed({
            reason: failureReason(failureKindOf(list.error)),
          })}
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.status === 'success' && <PlaylistLinks items={list.data.items} />}
      {creating && (
        <NewPlaylistDialog
          onClose={() => {
            setCreating(false);
          }}
        />
      )}
    </section>
  );
}
