import { hitLine } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { detailPath } from '@features/search/core/routes';
import { HitControls } from '@features/search/view/hit/Controls';
import { HitNotes, OwnedNote } from '@features/search/view/hit/Notes';
import { useWatchedRow } from '@features/search/view/hit/WatchedRows';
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
  const watched = useWatchedRow();
  return (
    <li ref={watched} className="hit">
      <Thumb
        url={hit.imageUrl}
        label={hit.title}
        size="head"
        round={hit.kind === 'artist' ? 'round' : 'square'}
      />
      <div className="hit-body">
        {path === null ? (
          <span className="hit-title">{hit.title}</span>
        ) : (
          <ActionLink
            action="track-detail.result.open"
            to={path}
            className="hit-title"
            onGuardedAct={() => {
              tap?.onTap(hit, position);
            }}
          >
            {hit.title}
          </ActionLink>
        )}
        <p className="hit-line">
          {hitLine(hit)}
          {hit.durationSeconds !== null && ` · ${formatDuration(hit.durationSeconds)}`}
        </p>
        <OwnedNote hit={hit} variant="line" />
        <HitNotes hit={hit} variant="line" />
      </div>
      <div className="hit-actions">
        <HitControls hit={hit} actions={actions} />
      </div>
    </li>
  );
}
