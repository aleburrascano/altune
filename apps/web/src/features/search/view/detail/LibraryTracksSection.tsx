import { playlistLabel } from '@features/search/core/display';
import type { AcquisitionStatus } from '@features/search/core/hit';
import type { LibraryTrack, LibraryTrackPage } from '@features/search/core/owned';
import { libraryTracksOptions } from '@features/search/core/queries';
import { useOpenPlaylistSheet, useSearchPorts } from '@features/search/view/SearchProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import { failureReason, formatDuration, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useId } from 'react';

const NO_IDENTITY = '';
const ICON_PX = 18;

function statusText(status: AcquisitionStatus): string {
  switch (status) {
    case 'pending':
      return strings.library.track.pending.status;
    case 'failed':
      return strings.library.track.failed.status;
    case 'ready':
    case 'unknown':
      return strings.library.track.ready.status;
  }
}

interface LibraryRowProps {
  track: LibraryTrack;
}

function LibraryRow({ track }: LibraryRowProps) {
  const openSheet = useOpenPlaylistSheet();
  const detail = [track.artist, track.album].filter((part) => part !== null).join(' · ');
  return (
    <li className="hit lib">
      <div className="hit-body">
        <span className="hit-title">{track.title}</span>
        <span className="hit-line">{detail}</span>
      </div>
      <span className="hit-line num">
        {track.durationSeconds === null ? '' : `${formatDuration(track.durationSeconds)} · `}
        {statusText(track.status)}
      </span>
      <ActionButton
        action="playlists.picker.open"
        className="icon-btn"
        aria-label={strings.library.track.addToPlaylist.label({ title: track.title })}
        title={strings.library.addToPlaylist.action}
        onAct={() => {
          openSheet({ trackIds: [track.id], label: playlistLabel(track.title, track.artist) });
        }}
      >
        <Icon name="addCircle" size={ICON_PX} />
      </ActionButton>
    </li>
  );
}

interface LibraryListProps {
  page: LibraryTrackPage;
}

function LibraryList({ page }: LibraryListProps) {
  if (page.items.length === 0) {
    return (
      <div className="empty">
        <p>{strings.search.library.empty}</p>
      </div>
    );
  }
  return (
    <>
      <p className="muted num">{strings.search.library.count({ count: page.total })}</p>
      <ul className="hits">
        {page.items.map((track) => (
          <LibraryRow key={track.id} track={track} />
        ))}
      </ul>
      {page.hasMore && (
        <p className="muted num">
          {strings.search.library.partial.status({ shown: page.items.length, total: page.total })}
        </p>
      )}
    </>
  );
}

interface LibraryTracksSectionProps {
  by: 'album' | 'artist';
  identityKey: string | null;
}

export function LibraryTracksSection({ by, identityKey }: LibraryTracksSectionProps) {
  const { detail } = useSearchPorts();
  const headingId = useId();
  const library = useQuery({
    ...libraryTracksOptions(detail, { by, identityKey: identityKey ?? NO_IDENTITY }),
    enabled: identityKey !== null,
  });
  if (identityKey === null) return null;
  return (
    <section aria-labelledby={headingId} className="section">
      <div className="section-head">
        <h2 id={headingId} className="section-title">
          {strings.search.library.title}
        </h2>
      </div>
      {library.isError && (
        <RetryNotice
          text={strings.search.load.failed({ reason: failureReason(failureKindOf(library.error)) })}
          action="discover.library.retry"
          error={library.error}
          onRetry={() => {
            void library.refetch();
          }}
        />
      )}
      {library.data === undefined ? (
        !library.isError && <Loading label={strings.search.library.loading.status} />
      ) : (
        <LibraryList page={library.data} />
      )}
    </section>
  );
}
