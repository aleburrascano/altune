import { hitLine } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { libraryCountText } from '@features/search/core/owned';
import { detailPath } from '@features/search/core/routes';
import { FavoriteToggle } from '@features/search/view/hit/Controls';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';
import { ActionLink } from '@shared/actions';
import { Thumb } from '@shared/ui';

interface ResultCardProps {
  hit: Hit;
  actions: RowActions;
  position: number;
  tap?: ResultTap;
}

function cardLine(hit: Hit): string {
  return hit.kind === 'artist' ? '' : hitLine(hit);
}

export function ResultCard({ hit, actions, position, tap }: ResultCardProps) {
  const path = detailPath(hit, tap?.searchId ?? null);
  const round = hit.kind === 'artist';
  const owned = libraryCountText(hit);
  const line = cardLine(hit);
  return (
    <li className="sx-card">
      <div className={round ? 'card center' : 'card'}>
        <Thumb
          url={hit.imageUrl}
          label={hit.title}
          size="fill"
          round={round ? 'round' : 'square'}
        />
        <div>
          {path === null ? (
            <span className="name">{hit.title}</span>
          ) : (
            <ActionLink
              action="track-detail.result.open"
              to={path}
              className="name"
              onGuardedAct={() => {
                tap?.onTap(hit, position);
              }}
            >
              {hit.title}
            </ActionLink>
          )}
          {line !== '' && <span className="sub">{line}</span>}
          {owned !== null && <span className="sub num">{owned}</span>}
        </div>
      </div>
      <FavoriteToggle hit={hit} actions={actions} size="row" />
    </li>
  );
}
