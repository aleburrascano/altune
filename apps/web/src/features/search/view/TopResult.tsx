import { hitLine } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { libraryCountText } from '@features/search/core/owned';
import { detailPath } from '@features/search/core/routes';
import { Artwork } from '@features/search/view/Artwork';
import { HitControls } from '@features/search/view/hit/Controls';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import { formatDuration } from '@shared/ui';

interface TopResultProps {
  hit: Hit;
  actions: RowActions;
  tap: ResultTap;
}

export function TopResult({ hit, actions, tap }: TopResultProps) {
  const path = detailPath(hit, tap.searchId);
  const owned = libraryCountText(hit);
  return (
    <section aria-label={strings.search.results.top.title} className="sx-top">
      <Artwork url={hit.imageUrl} title={hit.title} round={hit.kind === 'artist'} hero />
      <div className="sx-top-body">
        <h2 className="kicker">{strings.search.results.top.title}</h2>
        {path === null ? (
          <span className="sx-top-title">{hit.title}</span>
        ) : (
          <ActionLink
            action="track-detail.result.open"
            to={path}
            className="sx-top-title"
            onGuardedAct={() => {
              tap.onTap(hit, 0);
            }}
          >
            {hit.title}
          </ActionLink>
        )}
        <p className="hit-line num">
          {hitLine(hit)}
          {hit.durationSeconds !== null && ` · ${formatDuration(hit.durationSeconds)}`}
        </p>
        {owned !== null && <p className="hit-line owned-note">{owned}</p>}
        <div className="hit-actions">
          <HitControls hit={hit} actions={actions} />
        </div>
      </div>
    </section>
  );
}
