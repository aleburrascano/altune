import { useId } from 'react';
import { useQuery } from '@tanstack/react-query';
import { failureKindOf } from '@shared/failure';
import { Loading, RetryNotice, countLabel, failureText, formatDuration } from '@shared/ui';
import type { LibraryTrack, LibraryTrackPage, OwnedStatus } from '@features/search/core/hit';
import { libraryTracksOptions } from '@features/search/core/queries';
import { useOpenPlaylistSheet, useSearchPorts } from '@features/search/view/SearchProvider';

const NO_IDENTITY = '';

function statusText(status: OwnedStatus): string {
  switch (status) {
    case 'pending':
      return 'Downloading…';
    case 'failed':
      return 'Download failed';
    case 'ready':
    case 'unknown':
      return 'In library';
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
      <button
        type="button"
        className="button"
        aria-label={`Add ${track.title} to a playlist`}
        onClick={() => {
          openSheet({ trackIds: [track.id], label: `${track.title} — ${track.artist}` });
        }}
      >
        Add to playlist
      </button>
    </li>
  );
}

interface LibraryListProps {
  page: LibraryTrackPage;
}

function LibraryList({ page }: LibraryListProps) {
  if (page.items.length === 0) {
    return <p className="muted">Nothing from here is in your library yet.</p>;
  }
  return (
    <>
      <p className="muted">{countLabel(page.total, 'track')} in your library</p>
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
        In your library
      </h2>
      {library.isError && (
        <RetryNotice
          text={failureText('load', failureKindOf(library.error))}
          onRetry={() => {
            void library.refetch();
          }}
        />
      )}
      {library.data === undefined ? (
        !library.isError && <Loading label="Loading your library…" />
      ) : (
        <LibraryList page={library.data} />
      )}
    </section>
  );
}
