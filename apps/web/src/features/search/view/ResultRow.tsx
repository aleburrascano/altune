import { Link } from 'react-router-dom';
import type { Hit } from '@features/search/core/hit';
import { formatDuration, hitLine } from '@features/search/core/display';
import { libraryCountText } from '@features/search/core/owned';
import { detailPath } from '@features/search/core/routes';
import { HitControls } from '@features/search/view/HitControls';
import type { RowActions } from '@features/search/view/useRowActions';

interface ThumbProps {
  url: string | null;
  round: 'round' | 'square';
}

export function Thumb({ url, round }: ThumbProps) {
  return (
    <div className={round === 'round' ? 'thumb thumb-round' : 'thumb'} aria-hidden="true">
      {url !== null && <img src={url} alt="" loading="lazy" className="thumb-image" />}
    </div>
  );
}

interface ResultRowProps {
  hit: Hit;
  actions: RowActions;
}

export function ResultRow({ hit, actions }: ResultRowProps) {
  const path = detailPath(hit);
  const owned = libraryCountText(hit);
  return (
    <li className="result-row">
      <Thumb url={hit.imageUrl} round={hit.kind === 'artist' ? 'round' : 'square'} />
      <div className="result-main">
        {path === null ? (
          <span className="result-title">{hit.title}</span>
        ) : (
          <Link to={path} className="result-title">
            {hit.title}
          </Link>
        )}
        <p className="muted result-line">
          {hitLine(hit)}
          {hit.durationSeconds !== null && ` · ${formatDuration(hit.durationSeconds)}`}
        </p>
        {owned !== null && <p className="result-line owned-note">{owned}</p>}
      </div>
      <HitControls hit={hit} actions={actions} />
    </li>
  );
}
