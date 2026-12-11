import { hitKey } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { ResultRow } from '@features/search/view/ResultRow';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';

interface HitListProps {
  hits: readonly Hit[];
  actions: RowActions;
  tap?: ResultTap;
}

export function HitList({ hits, actions, tap }: HitListProps) {
  return (
    <ul className="result-list">
      {hits.map((hit, index) => (
        <ResultRow
          key={hitKey(hit, index)}
          hit={hit}
          actions={actions}
          position={index}
          {...(tap === undefined ? null : { tap })}
        />
      ))}
    </ul>
  );
}
