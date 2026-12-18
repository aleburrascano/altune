import type { HitSource } from '@features/search/core/hit';
import { artistUnreleasedOptions } from '@features/search/core/queries';
import { artistUnreleasedPath } from '@features/search/core/routes';
import { RAIL_CAP } from '@features/search/core/unreleased';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import { UnreleasedUnavailable } from '@features/search/view/unreleased/Unavailable';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import { useQuery } from '@tanstack/react-query';
import { useId } from 'react';

interface ArtistUnreleasedProps {
  source: HitSource;
  artistName: string;
  artistPath: string | null;
}

export function ArtistUnreleased({ source, artistName, artistPath }: ArtistUnreleasedProps) {
  const { detail } = useSearchPorts();
  const headingId = useId();
  const unreleased = useQuery(artistUnreleasedOptions(detail, source, artistName, ''));
  if (unreleased.isError) {
    return (
      <UnreleasedUnavailable
        error={unreleased.error}
        action="artist-detail.list.retry"
        onRetry={() => {
          void unreleased.refetch();
        }}
      />
    );
  }
  if (unreleased.data === undefined) {
    return (
      <p role="status" className="muted">
        {strings.search.unreleased.checking.status}
      </p>
    );
  }
  if (unreleased.data.items.length === 0) {
    return unreleased.data.pending ? (
      <p role="status" className="muted">
        {strings.search.unreleased.stillChecking.status}
      </p>
    ) : null;
  }
  const { items } = unreleased.data;
  return (
    <section aria-labelledby={headingId} className="section">
      <div className="section-head">
        <h2 id={headingId} className="section-title">
          {strings.search.unreleased.title}
        </h2>
        {artistPath !== null && (
          <ActionLink
            action="artist-detail.unreleased.open"
            to={artistUnreleasedPath(artistPath)}
            className="link"
          >
            {strings.search.unreleased.seeAllCount.action({ count: items.length })}
          </ActionLink>
        )}
      </div>
      <UnreleasedList hits={items.slice(0, RAIL_CAP)} artistName={artistName} layout="rail" />
      {unreleased.data.pending && (
        <p role="status" className="muted">
          {strings.search.unreleased.list.finding.status}
        </p>
      )}
    </section>
  );
}
