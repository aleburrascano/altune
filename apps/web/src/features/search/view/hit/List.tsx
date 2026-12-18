import { hitKey } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import { ResultCard } from '@features/search/view/results/ResultCard';
import { ResultRow } from '@features/search/view/results/ResultRow';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';

export type ListShape = 'rows' | 'rail' | 'cards';

const SHAPE_CLASS: Record<ListShape, string> = {
  rows: 'hits',
  rail: 'rail-row sx-cards',
  cards: 'cards sx-cards',
};

interface HitListProps {
  hits: readonly Hit[];
  actions: RowActions;
  tap?: ResultTap;
  shape?: ListShape;
  label?: string;
}

export function HitList({ hits, actions, tap, shape = 'rows', label }: HitListProps) {
  const Item = shape === 'rows' ? ResultRow : ResultCard;
  return (
    <ul className={SHAPE_CLASS[shape]} aria-label={label}>
      {hits.map((hit, index) => (
        <Item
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
