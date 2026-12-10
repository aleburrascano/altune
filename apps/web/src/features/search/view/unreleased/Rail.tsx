import { useId } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import type { HitSource } from '@features/search/core/hit';
import { artistUnreleasedOptions } from '@features/search/core/queries';
import { artistUnreleasedPath } from '@features/search/core/routes';
import { RAIL_CAP } from '@features/search/core/unreleased';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';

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
      <p role="status" className="muted">
        Unreleased tracks aren't available right now.
      </p>
    );
  }
  if (unreleased.data === undefined) {
    return (
      <p role="status" className="muted">
        Checking for unreleased tracks…
      </p>
    );
  }
  if (unreleased.data.items.length === 0) {
    return unreleased.data.pending ? (
      <p role="status" className="muted">
        Still checking for unreleased tracks. Check back in a moment.
      </p>
    ) : null;
  }
  const { items } = unreleased.data;
  return (
    <section aria-labelledby={headingId} className="grid gap-2">
      <h2 id={headingId} className="section-title">
        Unreleased
      </h2>
      {artistPath !== null && (
        <Link to={artistUnreleasedPath(artistPath)}>{`See all (${String(items.length)})`}</Link>
      )}
      <UnreleasedList hits={items.slice(0, RAIL_CAP)} artistName={artistName} />
    </section>
  );
}
