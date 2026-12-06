import { useId } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { HitSource } from '@features/search/core/hit';
import type { UnreleasedHit } from '@features/search/core/hit';
import { artistUnreleasedOptions } from '@features/search/core/queries';
import { useSearchPorts } from '@features/search/view/SearchProvider';

interface UnreleasedRowProps {
  item: UnreleasedHit;
}

function UnreleasedRow({ item }: UnreleasedRowProps) {
  return (
    <li className="library-row">
      <div className="result-main">
        <span className="result-title">{item.title}</span>
        <span className="muted result-line">
          {item.releaseDate ?? 'Release date not known'}
          {item.versionCount > 1 && ` · ${String(item.versionCount)} versions`}
          {item.offStreaming && ' · Not on streaming services'}
        </span>
      </div>
      {item.openUrl !== null && (
        <a href={item.openUrl} target="_blank" rel="noopener noreferrer" className="result-line">
          Open on {item.openHost ?? 'the web'}
        </a>
      )}
    </li>
  );
}

interface ArtistUnreleasedProps {
  source: HitSource;
  artistName: string;
}

export function ArtistUnreleased({ source, artistName }: ArtistUnreleasedProps) {
  const { detail } = useSearchPorts();
  const headingId = useId();
  const unreleased = useQuery(artistUnreleasedOptions(detail, source, artistName));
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
  return (
    <section aria-labelledby={headingId} className="grid gap-2">
      <h2 id={headingId} className="section-title">
        Unreleased
      </h2>
      <ul className="result-list">
        {unreleased.data.items.map((item) => (
          <UnreleasedRow key={item.identityKey} item={item} />
        ))}
      </ul>
    </section>
  );
}
