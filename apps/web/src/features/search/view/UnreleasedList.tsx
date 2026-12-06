import type { UnreleasedHit } from '@features/search/core/hit';
import { countLabel } from '@features/search/core/display';
import { Thumb } from '@features/search/view/ResultRow';

interface UnreleasedCardProps {
  hit: UnreleasedHit;
}

function UnreleasedCard({ hit }: UnreleasedCardProps) {
  const details = [
    hit.artistName,
    hit.releaseDate,
    hit.versionCount > 1 ? countLabel(hit.versionCount, 'version') : null,
    hit.offStreaming ? 'Not on streaming services' : null,
  ].filter((part) => part !== null && part !== '');
  return (
    <li className="result-row unreleased-row">
      <Thumb url={hit.coverUrl} round="square" />
      <div className="result-main">
        <span className="result-title">{hit.title}</span>
        <p className="muted result-line">{details.join(' · ')}</p>
        {hit.openUrl !== null && (
          <a href={hit.openUrl} target="_blank" rel="noreferrer noopener" className="result-line">
            {`Open ${hit.title} on ${hit.openHost ?? 'the web'}`}
          </a>
        )}
      </div>
    </li>
  );
}

interface UnreleasedListProps {
  hits: readonly UnreleasedHit[];
}

export function UnreleasedList({ hits }: UnreleasedListProps) {
  return (
    <ul className="result-list">
      {hits.map((hit) => (
        <UnreleasedCard key={hit.identityKey} hit={hit} />
      ))}
    </ul>
  );
}
