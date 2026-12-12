import type { LibraryTrack, LibraryTrackPage, OwnedStatus } from '@features/search/core/hit';
import { libraryTracksOptions } from '@features/search/core/queries';
import { useOpenPlaylistSheet, useSearchPorts } from '@features/search/view/SearchProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { failureReason, formatDuration, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useId } from 'react';

const NO_IDENTITY = '';

function statusText(status: OwnedStatus): string {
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
    <li className="library-row">
      <div className="result-main">
        <span className="result-title">{track.title}</span>
        <span className="muted result-line">{detail}</span>
      </div>
      <span className="muted result-line">
        {track.durationSeconds === null ? '' : `${formatDuration(track.durationSeconds)} · `}
        {statusText(track.status)}
      </span>
      <ActionButton
        action="playlists.picker.open"
        className="button"
        aria-label={strings.library.track.addToPlaylist.label({ title: track.title })}
        onAct={() => {
          openSheet({ trackIds: [track.id], label: `${track.title} — ${track.artist}` });
        }}
      >
        {strings.library.addToPlaylist.action}
      </ActionButton>
    </li>
  );
}

interface LibraryListProps {
  page: LibraryTrackPage;
}

function LibraryList({ page }: LibraryListProps) {
  if (page.items.length === 0) {
    return <p className="muted">{strings.search.library.empty}</p>;
  }
  return (
    <>
      <p className="muted">{strings.search.library.count({ count: page.total })}</p>
      <ul className="result-list">
        {page.items.map((track) => (
          <LibraryRow key={track.id} track={track} />
        ))}
      </ul>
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
    <section aria-labelledby={headingId} className="grid gap-2">
      <h2 id={headingId} className="section-title">
        {strings.search.library.title}
      </h2>
      {library.isError && (
        <RetryNotice
          text={strings.search.load.failed({ reason: failureReason(failureKindOf(library.error)) })}
          action="discover.library.retry"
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
