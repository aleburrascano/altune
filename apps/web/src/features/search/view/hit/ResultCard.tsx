import { hitLine } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { detailPath } from '@features/search/core/routes';
import { FavoriteToggle } from '@features/search/view/hit/Controls';
import { HitNotes, OwnedNote } from '@features/search/view/hit/Notes';
import { useWatchedRow } from '@features/search/view/hit/WatchedRows';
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
  const line = cardLine(hit);
  const watched = useWatchedRow();
  return (
    <li ref={watched} className="sx-card">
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
          <OwnedNote hit={hit} variant="sub" />
          <HitNotes hit={hit} variant="sub" />
        </div>
      </div>
      <FavoriteToggle hit={hit} actions={actions} size="row" />
    </li>
  );
}
