import { hitLine } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { libraryCountText } from '@features/search/core/owned';
import { detailPath } from '@features/search/core/routes';
import { HitControls } from '@features/search/view/hit/Controls';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';
import { ActionLink } from '@shared/actions';
import { formatDuration, Thumb } from '@shared/ui';

interface ResultRowProps {
  hit: Hit;
  actions: RowActions;
  position: number;
  tap?: ResultTap;
}

export function ResultRow({ hit, actions, position, tap }: ResultRowProps) {
  const path = detailPath(hit, tap?.searchId ?? null);
  const owned = libraryCountText(hit);
  return (
    <li className="result-row">
      <Thumb url={hit.imageUrl} round={hit.kind === 'artist' ? 'round' : 'square'} />
      <div className="result-main">
        {path === null ? (
          <span className="result-title">{hit.title}</span>
        ) : (
          <ActionLink
            action="track-detail.result.open"
            to={path}
            className="result-title"
            onGuardedAct={() => {
              tap?.onTap(hit, position);
            }}
          >
            {hit.title}
          </ActionLink>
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
