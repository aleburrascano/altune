import type { Hit } from '@features/search/core/hit';
import { hitKey } from '@features/search/core/display';
import { ResultRow } from '@features/search/view/ResultRow';
import type { RowActions } from '@features/search/view/useRowActions';

interface HitListProps {
  hits: readonly Hit[];
  actions: RowActions;
}

export function HitList({ hits, actions }: HitListProps) {
  return (
    <ul className="result-list">
      {hits.map((hit, index) => (
        <ResultRow key={hitKey(hit, index)} hit={hit} actions={actions} />
      ))}
    </ul>
  );
}
