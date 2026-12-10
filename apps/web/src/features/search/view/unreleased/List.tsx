import { useState } from 'react';
import type { UnreleasedHit } from '@features/search/core/hit';
import { detailLine, hasManyVersions } from '@features/search/core/unreleased';
import { VersionsSheet } from '@features/search/view/unreleased/VersionsSheet';
import { Thumb, countLabel } from '@shared/ui';

interface UnreleasedCardProps {
  hit: UnreleasedHit;
}

function UnreleasedCard({ hit }: UnreleasedCardProps) {
  const [showVersions, setShowVersions] = useState(false);
  return (
    <li className="result-row unreleased-row">
      <Thumb url={hit.coverUrl} round="square" />
      <div className="result-main">
        <span className="result-title">{hit.title}</span>
        <p className="muted result-line">{detailLine(hit)}</p>
        {hit.openUrl !== null && (
          <a href={hit.openUrl} target="_blank" rel="noreferrer noopener" className="result-line">
            {`Open ${hit.title} on ${hit.openHost ?? 'the web'}`}
          </a>
        )}
        {hasManyVersions(hit) && (
          <button
            type="button"
            className="button"
            aria-label={`Show ${countLabel(hit.versions.length, 'version')} of ${hit.title}`}
            onClick={() => {
              setShowVersions(true);
            }}
          >
            {countLabel(hit.versions.length, 'version')}
          </button>
        )}
      </div>
      {showVersions && (
        <VersionsSheet
          hit={hit}
          onClose={() => {
            setShowVersions(false);
          }}
        />
      )}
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
